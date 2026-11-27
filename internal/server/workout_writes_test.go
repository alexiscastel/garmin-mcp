package server

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestWorkoutWriteNeedsApproval(t *testing.T) {
	for _, action := range []string{"accept", "decline", "unsupported"} {
		t.Run(action, func(t *testing.T) {
			var posts atomic.Int32
			var asks atomic.Int32
			clientOpts := &mcp.ClientOptions{}
			if action != "unsupported" {
				clientOpts.ElicitationHandler = func(_ context.Context, req *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
					asks.Add(1)
					if !strings.Contains(req.Params.Message, "BARBELL_BACK_SQUAT") {
						t.Error("approval omitted the workout payload")
					}
					return &mcp.ElicitResult{Action: action, Content: map[string]any{"approve": action == "accept"}}, nil
				}
			}
			session, _ := connectUnofficialWithOptions(t, false, func(w http.ResponseWriter, r *http.Request) {
				switch r.Method + " " + r.URL.Path {
				case "GET /userprofile-service/socialProfile":
					fmt.Fprint(w, `{"profileId":1234}`)
				case "POST /workout-service/workout":
					posts.Add(1)
					fmt.Fprint(w, `{"workoutId":7}`)
				default:
					t.Errorf("unexpected %s", r.URL)
					http.NotFound(w, r)
				}
			}, clientOpts, WithWorkoutWrites())
			ctx := context.Background()
			preview, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "garmin_create_strength_workout", Arguments: map[string]any{
				"name":  "Mock workout",
				"steps": []any{map[string]any{"exercise": "back squat", "sets": []any{map[string]any{"reps": 5}}}},
			}})
			if err != nil || preview.IsError || posts.Load() != 0 {
				t.Fatalf("unexpected preview: %+v %v", preview, err)
			}
			id := preview.StructuredContent.(map[string]any)["confirmation_id"]
			params := &mcp.CallToolParams{Name: "garmin_execute_workout_change", Arguments: map[string]any{"confirmation_id": id}}
			result, err := session.CallTool(ctx, params)
			if err != nil || result.IsError != (action != "accept") {
				t.Fatalf("unexpected result: %+v %v", result.Content[0], err)
			}
			wantPosts, wantAsks := int32(0), int32(1)
			if action == "accept" {
				wantPosts = 1
			}
			if action == "unsupported" {
				wantAsks = 0
			}
			replay, err := session.CallTool(ctx, params)
			if err != nil || !replay.IsError || posts.Load() != wantPosts || asks.Load() != wantAsks {
				t.Fatalf("unexpected replay: %+v %v, posts=%d, asks=%d", replay, err, posts.Load(), asks.Load())
			}
		})
	}
}

func TestWorkoutConfirmationExpiryAndSessionOwnership(t *testing.T) {
	one, two := new(mcp.ServerSession), new(mcp.ServerSession)
	approvals := &workoutApprovals{pending: map[string]pendingWorkoutChange{
		"expired": {owner: one, expires: time.Now().Add(-time.Minute)},
		"fresh":   {owner: one, expires: time.Now().Add(time.Minute)},
	}}
	if _, err := approvals.confirmation(one, "expired", false, ""); err == nil {
		t.Fatal("accepted expired confirmation")
	}
	if _, err := approvals.confirmation(two, "fresh", false, ""); err == nil {
		t.Fatal("accepted another session's confirmation")
	}
	if _, err := approvals.confirmation(one, "fresh", false, ""); err != nil {
		t.Fatal(err)
	}
}

func TestRemoteWriteRejectsMissingAuthenticatedContext(t *testing.T) {
	session, _ := connectUnofficialWithOptions(t, true, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unauthenticated write handler reached Garmin: %s", r.URL)
		http.NotFound(w, r)
	}, nil, WithWorkoutWrites())
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "garmin_schedule_workout", Arguments: map[string]any{"workout_id": 1, "date": "2027-01-01"},
	})
	if err != nil || !result.IsError || !strings.Contains(result.Content[0].(*mcp.TextContent).Text, "authenticated MCP") {
		t.Fatalf("expected unauthenticated rejection, got %+v %v", result, err)
	}
}
