package server

import (
	"context"
	"fmt"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"net/http"
	"testing"

	"github.com/re3turn/garmin-mcp/internal/garmin"
)

func TestTrainingPlanPreviewsMixedWeek(t *testing.T) {
	draft := trainingPlanDraft{
		Name: "Mixed week",
		Days: []trainingPlanDay{
			{Date: "2027-03-08", Workouts: []trainingPlanWorkout{
				{WorkoutID: 12},
				{Strength: &garmin.StrengthDraft{Name: "Core", Steps: []garmin.StrengthStep{
					{Exercise: "Plank", Sets: []garmin.StrengthSet{{Seconds: 30}}},
				}}},
			}},
			{Date: "2027-03-09", Rest: true},
			{Date: "2027-03-10", Workouts: []trainingPlanWorkout{
				{Swim: &garmin.SwimDraft{Name: "Swim", Pool: garmin.PoolConfig{Length: 25, Unit: "meter"},
					Steps: []garmin.SwimStep{{Kind: "interval", Distance: 100}}}},
			}},
		},
	}
	result, err := validateTrainingPlan(draft)
	if err != nil {
		t.Fatal(err)
	}
	days := result.Days
	if result.TimeZone != "America/New_York" || result.CalendarChecked || len(days) != 3 ||
		days[0].Workouts[0].WorkoutID != 12 || days[0].Workouts[1].DraftID == "" || !days[1].Rest ||
		days[2].Workouts[0].DraftID == "" {
		t.Fatalf("unexpected plan: %+v", result)
	}
	draft.Days[0].Workouts = append(draft.Days[0].Workouts, draft.Days[0].Workouts[0])
	if _, err := validateTrainingPlan(draft); err == nil {
		t.Fatal("duplicate workout and date accepted")
	}
}

func TestTrainingPlanFlagsOccupiedDays(t *testing.T) {
	session, _ := connectUnofficial(t, false, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/graphql-gateway/graphql" {
			t.Errorf("unexpected calendar read %s %s", r.Method, r.URL)
		}
		fmt.Fprint(w, `{"data":{"workoutScheduleSummariesScalar":[
		  {"scheduleDate":"2027-01-01","workoutId":12},
		  {"scheduleDate":"2027-01-01","isRestDay":true},
		  {"scheduleDate":"2027-01-02","workoutName":"Coach session"}
		]}}`)
	})
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "garmin_preview_training_plan",
		Arguments: map[string]any{"name": "Preview", "check_calendar": true, "days": []any{
			map[string]any{"date": "2027-01-01", "workouts": []any{map[string]any{"workout_id": 12}}},
			map[string]any{"date": "2027-01-02", "rest": true},
		}},
	})
	if err != nil || result.IsError {
		t.Fatalf("preview failed: %+v, %v", result, err)
	}
	view := result.StructuredContent.(map[string]any)
	days := view["days"].([]any)
	first := days[0].(map[string]any)
	workout := first["workouts"].([]any)[0].(map[string]any)
	if view["calendar_checked"] != true || first["existing_schedule_entries"] != float64(1) ||
		workout["already_scheduled"] != true || days[1].(map[string]any)["existing_schedule_entries"] != float64(1) {
		t.Fatalf("unexpected schedule report: %+v", view)
	}
}
