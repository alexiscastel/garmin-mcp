package server

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/re3turn/garmin-mcp/internal/garmin"
)

const workoutConfirmationTTL = 5 * time.Minute
const maxPendingWorkoutChanges = 128

type pendingWorkoutChange struct {
	owner         *mcp.ServerSession
	expires       time.Time
	change        garmin.WorkoutChange
	approvalState string
}

type workoutApprovals struct {
	mu        sync.Mutex
	pending   map[string]pendingWorkoutChange
	lastWrite time.Time
}

func (a *workoutApprovals) stage(owner *mcp.ServerSession, change garmin.WorkoutChange) (any, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	for key, pending := range a.pending {
		if !now.Before(pending.expires) {
			delete(a.pending, key)
		}
	}
	if len(a.pending) >= maxPendingWorkoutChanges {
		return nil, fmt.Errorf("too many pending workout previews. Wait for old previews to expire")
	}
	id := rand.Text()
	expires := now.Add(workoutConfirmationTTL)
	a.pending[id] = pendingWorkoutChange{owner: owner, expires: expires, change: change}
	return map[string]any{"confirmation_id": id, "expires_at": expires.UTC(), "operation": change.Summary(), "payload": change.Payload()}, nil
}

func (a *workoutApprovals) confirmation(owner *mcp.ServerSession, id string, issueState bool, state string) (pendingWorkoutChange, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	pending, ok := a.pending[id]
	if !ok || pending.owner != owner || !time.Now().Before(pending.expires) {
		return pendingWorkoutChange{}, fmt.Errorf("confirmation is missing, expired, or from another MCP session")
	}
	if issueState {
		pending.approvalState = rand.Text()
		a.pending[id] = pending
		return pending, nil
	}
	if pending.approvalState != state {
		return pendingWorkoutChange{}, fmt.Errorf("approval does not match a pending request")
	}
	delete(a.pending, id)
	return pending, nil
}

func (a *workoutApprovals) takeWriteSlot() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if time.Since(a.lastWrite) < time.Second {
		return fmt.Errorf("workout writes are limited to one per second. Request a new preview")
	}
	a.lastWrite = time.Now()
	return nil
}

func (s *Server) workoutWriteAllowed(req *mcp.CallToolRequest) bool {
	return !s.remote || (req.Extra != nil && req.Extra.TokenInfo != nil && req.Extra.TokenInfo.UserID != "")
}

func addCreateWorkoutTool[Draft workoutDraft](server *mcp.Server, s *Server, approvals *workoutApprovals, tool *mcp.Tool) {
	mcp.AddTool(server, tool, func(ctx context.Context, req *mcp.CallToolRequest, draft Draft) (*mcp.CallToolResult, any, error) {
		if !s.workoutWriteAllowed(req) {
			return nil, nil, fmt.Errorf("authenticated MCP connection required")
		}
		account, err := s.connect.WorkoutAccount(ctx)
		if err != nil {
			return nil, nil, err
		}
		change, err := account.PrepareWorkout(draft)
		if err != nil {
			return nil, nil, err
		}
		preview, err := approvals.stage(req.Session, change)
		return nil, preview, err
	})
}

func (s *Server) addWorkoutWrites(server *mcp.Server) {
	approvals := &workoutApprovals{pending: make(map[string]pendingWorkoutChange)}
	endurance := localWorkoutTool("garmin_create_workout", "Stage running or cycling workout creation",
		"Stage a new structured workout. Review the payload, then use garmin_execute_workout_change to request explicit approval.")
	endurance.InputSchema = json.RawMessage(workoutPreviewSchema)
	addCreateWorkoutTool[garmin.WorkoutDraft](server, s, approvals, endurance)
	addCreateWorkoutTool[garmin.StrengthDraft](server, s, approvals, localWorkoutTool(
		"garmin_create_strength_workout", "Stage native strength workout creation",
		"Stage a strength workout with catalog exercise IDs and expanded sets. Execution requires a separate user approval."))
	addCreateWorkoutTool[garmin.SwimDraft](server, s, approvals, localWorkoutTool(
		"garmin_create_swim_workout", "Stage native pool workout creation",
		"Stage a pool workout with an explicit pool size and unit. Execution requires a separate user approval."))

	type scheduleInput struct {
		WorkoutID int64  `json:"workout_id" jsonschema:"Garmin workout library ID, as returned by create or list workouts."`
		Date      string `json:"date" jsonschema:"Local Garmin calendar date in YYYY-MM-DD format."`
	}
	mcp.AddTool(server, localWorkoutTool("garmin_schedule_workout", "Stage workout scheduling",
		"Stage placement of an existing workout on a Garmin calendar date. Execution requires a separate user approval."),
		func(ctx context.Context, req *mcp.CallToolRequest, in scheduleInput) (*mcp.CallToolResult, any, error) {
			if !s.workoutWriteAllowed(req) {
				return nil, nil, fmt.Errorf("authenticated MCP connection required")
			}
			account, err := s.connect.WorkoutAccount(ctx)
			if err != nil {
				return nil, nil, err
			}
			change, err := account.PrepareSchedule(in.WorkoutID, in.Date)
			if err != nil {
				return nil, nil, err
			}
			preview, err := approvals.stage(req.Session, change)
			return nil, preview, err
		})

	type executeInput struct {
		ConfirmationID string `json:"confirmation_id" jsonschema:"Single-use confirmation from a staged workout operation."`
	}
	mcp.AddTool(server, &mcp.Tool{
		Name:        "garmin_execute_workout_change",
		Title:       "Approve and execute a staged workout change",
		Description: "Ask the user to explicitly approve a staged Garmin workout creation or scheduling operation. Requires an MCP client that prompts for form elicitation.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false), OpenWorldHint: new(true)},
	}, func(ctx context.Context, req *mcp.CallToolRequest, in executeInput) (*mcp.CallToolResult, any, error) {
		if !s.workoutWriteAllowed(req) {
			return nil, nil, fmt.Errorf("authenticated MCP connection required")
		}
		init := req.Session.InitializeParams()
		if init == nil || init.Capabilities == nil || init.Capabilities.Elicitation == nil {
			return nil, nil, fmt.Errorf("MCP client must support user approval by form elicitation")
		}
		capabilities := init.Capabilities.Elicitation
		if capabilities.Form == nil && capabilities.URL != nil {
			return nil, nil, fmt.Errorf("MCP client does not support form elicitation")
		}
		roundTrip := init.ProtocolVersion >= "2026-07-28"
		response, _ := req.Params.InputResponses["approval"].(*mcp.ElicitResult)
		hasResponse := len(req.Params.InputResponses) > 0
		if (hasResponse && (!roundTrip || response == nil || req.Params.RequestState == "" || len(req.Params.InputResponses) != 1)) ||
			(!hasResponse && req.Params.RequestState != "") {
			return nil, nil, fmt.Errorf("invalid workout approval response")
		}
		issueState := roundTrip && !hasResponse
		pending, err := approvals.confirmation(req.Session, in.ConfirmationID, issueState, req.Params.RequestState)
		if err != nil {
			return nil, nil, err
		}
		ctx, cancel := context.WithDeadline(ctx, pending.expires)
		defer cancel()
		prompt := &mcp.ElicitParams{
			Mode: "form", Message: pending.change.Summary() + ". Approve the exact payload below?\n" + string(pending.change.Payload()),
			RequestedSchema: map[string]any{
				"type": "object", "required": []string{"approve"},
				"properties": map[string]any{"approve": map[string]any{"type": "boolean", "title": "Approve this Garmin change"}},
			},
		}
		if issueState {
			return &mcp.CallToolResult{InputRequests: mcp.InputRequestMap{"approval": prompt}, RequestState: pending.approvalState}, nil, nil
		}
		answer := response
		if !roundTrip {
			answer, err = req.Session.Elicit(ctx, prompt)
			if err != nil {
				return nil, nil, fmt.Errorf("could not obtain user approval from the MCP client: %w", err)
			}
		}
		if answer == nil || answer.Action != "accept" || answer.Content["approve"] != true {
			return nil, nil, fmt.Errorf("the user did not approve the Garmin change")
		}
		if err := approvals.takeWriteSlot(); err != nil {
			return nil, nil, err
		}
		account, err := s.connect.WorkoutAccount(ctx)
		if err != nil {
			return nil, nil, err
		}
		result, err := account.ExecuteWorkoutChange(ctx, pending.change)
		return nil, result, err
	})
}
