package garmin

import (
	"encoding/json"
	"math"
	"testing"
)

func TestWorkoutDraftMarshalPayload(t *testing.T) {
	draft := WorkoutDraft{
		Name:  "  Mile repeats  ",
		Sport: "running",
		Steps: []WorkoutStep{
			{Kind: "warmup", Duration: &WorkoutDuration{Unit: "minutes", Value: 10}},
			{Kind: "repeat", Iterations: 4, Steps: []WorkoutStep{
				{Kind: "interval", Duration: &WorkoutDuration{Unit: "miles", Value: 1}},
				{Kind: "recovery", Duration: &WorkoutDuration{Unit: "yards", Value: 100}},
			}},
			{Kind: "cooldown", Duration: &WorkoutDuration{Unit: "open"}},
		},
	}
	payload, err := draft.MarshalPayload()
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Name     string `json:"workoutName"`
		Segments []struct {
			Steps []workoutStepDTO `json:"workoutSteps"`
		} `json:"workoutSegments"`
	}
	if err := json.Unmarshal(payload, &got); err != nil {
		t.Fatal(err)
	}
	if got.Name != "Mile repeats" || len(got.Segments) != 1 || len(got.Segments[0].Steps) != 3 {
		t.Fatalf("unexpected payload: %s", payload)
	}
	steps := got.Segments[0].Steps
	if steps[0].Value == nil || *steps[0].Value != 600 {
		t.Fatalf("incorrect warmup duration: %+v", steps[0])
	}
	repeat := steps[1]
	if repeat.Type != "RepeatGroupDTO" || repeat.Iterations != 4 || len(repeat.Steps) != 2 {
		t.Fatalf("incorrect repeat block: %+v", repeat)
	}
	if mile, yard := repeat.Steps[0].Value, repeat.Steps[1].Value; mile == nil || yard == nil ||
		math.Abs(*mile-1609.344) > 1e-9 || math.Abs(*yard-91.44) > 1e-9 {
		t.Fatalf("incorrect distance conversion: %s", payload)
	}
	if repeat.Order != 2 || repeat.Steps[0].Order != 3 || repeat.Steps[1].Order != 4 ||
		steps[2].Order != 5 || steps[2].Condition["conditionTypeKey"] != "lap.button" || steps[2].Value != nil {
		t.Fatalf("incorrect step order or open duration: %s", payload)
	}
}

func TestWorkoutDraftRejectsInvalidSteps(t *testing.T) {
	recovery := WorkoutStep{Kind: "recovery", Duration: &WorkoutDuration{Unit: "seconds", Value: 30}}
	for name, step := range map[string]WorkoutStep{
		"missing duration":  {Kind: "interval"},
		"negative time":     {Kind: "interval", Duration: &WorkoutDuration{Unit: "seconds", Value: -1}},
		"infinite distance": {Kind: "interval", Duration: &WorkoutDuration{Unit: "miles", Value: math.Inf(1)}},
		"open with value":   {Kind: "interval", Duration: &WorkoutDuration{Unit: "open", Value: 1}},
		"empty repeat":      {Kind: "repeat", Iterations: 3},
		"nested repeat": {Kind: "repeat", Iterations: 3, Steps: []WorkoutStep{
			{Kind: "repeat", Iterations: 2, Steps: []WorkoutStep{recovery}},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			draft := WorkoutDraft{Name: "Invalid workout", Sport: "running", Steps: []WorkoutStep{step}}
			if payload, err := draft.MarshalPayload(); err == nil || payload != nil {
				t.Fatalf("expected validation failure, got %s and %v", payload, err)
			}
		})
	}
}
