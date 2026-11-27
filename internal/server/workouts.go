package server

import (
	"context"
	"encoding/json"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/re3turn/garmin-mcp/internal/garmin"
)

func localWorkoutTool(name, title, description string) *mcp.Tool {
	return &mcp.Tool{Name: name, Title: title, Description: description,
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)}}
}

type exerciseSearchInput struct {
	Query    string `json:"query,omitempty" jsonschema:"Exercise name, alias, or Garmin exercise ID."`
	Category string `json:"category,omitempty" jsonschema:"Optional Garmin category filter."`
	Limit    int    `json:"limit,omitempty" jsonschema:"Default 20, maximum 50."`
}

type workoutDraft interface {
	MarshalPayload() (json.RawMessage, error)
}

func previewWorkout[Draft workoutDraft](_ context.Context, draft Draft) (any, error) {
	payload, err := draft.MarshalPayload()
	if err != nil {
		return nil, err
	}
	return map[string]any{"payload": payload}, nil
}

func (s *Server) addWorkoutTools(server *mcp.Server) {
	addTool(server, &mcp.Tool{
		Name:        "garmin_preview_training_plan",
		Title:       "Preview a dated multisport plan",
		Description: "Validate plan dates, rest days, workout IDs, and inline strength or swim workouts. Optionally read Garmin's schedule to flag occupied dates.",
		Annotations: readsGarmin,
	}, s.previewTrainingPlan)
	preview := localWorkoutTool("garmin_preview_workout", "Preview running or cycling workout",
		"Validate a running or cycling workout and generate its Garmin Connect payload locally.")
	preview.InputSchema = json.RawMessage(workoutPreviewSchema)
	addTool(server, preview, previewWorkout[garmin.WorkoutDraft])
	addTool(server, localWorkoutTool("garmin_preview_strength_workout", "Preview native strength workout",
		"Resolve exact Garmin exercises and generate a strength workout payload with each set as a separate step."),
		previewWorkout[garmin.StrengthDraft])
	addTool(server, localWorkoutTool("garmin_preview_swim_workout", "Preview native pool swimming workout",
		"Generate a pool workout with explicit yards or meters, stroke, equipment, drills, and fixed rest."),
		func(_ context.Context, draft garmin.SwimDraft) (any, error) { return draft.Preview() })
	addTool(server, localWorkoutTool("garmin_search_exercises", "Search Garmin strength exercises",
		"Search the curated catalog for Garmin exercise identifiers. Use an exact result when building a workout."),
		func(_ context.Context, in exerciseSearchInput) (any, error) {
			results, err := garmin.SearchExercises(in.Query, in.Category, in.Limit)
			return map[string]any{"results": results}, err
		})
	addTool(server, localWorkoutTool("garmin_workout_capabilities", "Discover structured workout capabilities",
		"List the locally supported workout types and whether the server can store or schedule the drafts."),
		func(_ context.Context, _ struct{}) (any, error) {
			return map[string]any{
				"preview_sports":      []string{"running", "cycling", "strength_training", "pool_swimming"},
				"exercise_catalog":    "curated",
				"writes":              s.workoutWrites,
				"watch_sync_verified": false,
			}, nil
		})
}
