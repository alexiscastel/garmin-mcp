package garmin

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"
)

type nativeWorkout struct {
	Sport    map[string]any    `json:"sportType"`
	Pool     float64           `json:"poolLength"`
	PoolUnit map[string]string `json:"poolLengthUnit"`
	Segments []struct {
		Steps []workoutStepDTO `json:"workoutSteps"`
	} `json:"workoutSegments"`
}

func decodeWorkout(t *testing.T, raw json.RawMessage, err error) nativeWorkout {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	var workout nativeWorkout
	if err := json.Unmarshal(raw, &workout); err != nil {
		t.Fatal(err)
	}
	if len(workout.Segments) != 1 {
		t.Fatalf("segments: %s", raw)
	}
	return workout
}

func TestStrengthWorkoutPreservesSets(t *testing.T) {
	raw, err := (StrengthDraft{Name: "Strength", Steps: []StrengthStep{
		{Exercise: "back squat", Sets: []StrengthSet{
			{Reps: 8, Warmup: true, Weight: &StrengthWeight{45, "lb", "total"}, RestAfter: &StrengthRest{Seconds: 30}},
			{Reps: 6, Weight: &StrengthWeight{60, "kg", "total"}},
		}},
		{Exercise: "PUSH_UP/PUSH_UP", Sets: []StrengthSet{{Open: true}}},
		{Exercise: "Plank", Sets: []StrengthSet{{Seconds: 45, Notes: "Brace"}}},
	}}).MarshalPayload()
	workout := decodeWorkout(t, raw, err)
	steps := workout.Segments[0].Steps
	if workout.Sport["sportTypeKey"] != "strength_training" || len(steps) != 5 {
		t.Fatal(string(raw))
	}
	for i, step := range steps {
		if step.Type != "ExecutableStepDTO" || step.Order != i+1 {
			t.Fatalf("step %d incorrect: %+v", i, step)
		}
	}
	if steps[0].Exercise != "BARBELL_BACK_SQUAT" || steps[0].Kind["stepTypeKey"] != "warmup" ||
		math.Abs(*steps[0].Weight-20411.65665) > 1e-5 || *steps[2].Weight != 60000 ||
		steps[0].Condition["conditionTypeKey"] != "reps" || *steps[0].Value != 8 ||
		steps[1].Kind["stepTypeKey"] != "rest" || *steps[1].Value != 30 ||
		steps[3].Weight != nil || steps[3].Condition["conditionTypeKey"] != "lap.button" ||
		steps[4].Description != "Brace" || steps[4].Condition["conditionTypeKey"] != "time" {
		t.Fatal(string(raw))
	}
}

func TestStrengthRejectsUnknownOrInvalidInput(t *testing.T) {
	for _, tc := range []struct {
		exercise string
		set      StrengthSet
		want     string
	}{
		{"Psh-up", StrengthSet{Reps: 3}, "Try Push-up"},
		{"Plank", StrengthSet{Reps: 3, Seconds: 20}, "exactly one"},
		{"Plank", StrengthSet{Seconds: 20, Weight: &StrengthWeight{15, "kg", ""}}, "weight basis"},
	} {
		_, err := (StrengthDraft{Name: "Invalid", Steps: []StrengthStep{{Exercise: tc.exercise, Sets: []StrengthSet{tc.set}}}}).MarshalPayload()
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%q: %v", tc.exercise, err)
		}
	}
	result, err := SearchExercises("press", "bench_press", 1)
	if err != nil || len(result) != 1 || result[0].Category != "BENCH_PRESS" {
		t.Fatalf("unexpected search result: %+v %v", result, err)
	}
}

func TestPoolWorkoutUnitsAndPacing(t *testing.T) {
	for _, pool := range []PoolConfig{{25, "yard"}, {25, "meter"}, {50, "meter"}} {
		t.Run(fmt.Sprintf("%g %s", pool.Length, pool.Unit), func(t *testing.T) {
			step := SwimStep{Kind: "interval", Distance: 100, Stroke: "freestyle", Equipment: "fins",
				Drill: "kick", Repeats: 3, RestSeconds: 20, Pace: &SwimPace{120, "per_100_m"}}
			wantMeters := 100.0
			if pool.Unit == "yard" {
				step.Pace.Unit, wantMeters = "per_100_yd", 91.44
			}
			preview, err := (SwimDraft{Name: "Pool intervals", Pool: pool, Steps: []SwimStep{step}}).Preview()
			workout := decodeWorkout(t, preview.Payload, err)
			steps := workout.Segments[0].Steps
			if workout.Pool != pool.Length || workout.PoolUnit["unitKey"] != pool.Unit ||
				len(steps) != 5 || *steps[0].Value != wantMeters ||
				steps[0].Stroke["strokeTypeKey"] != "free" || steps[0].Equipment["equipmentTypeId"] != float64(1) ||
				steps[0].Drill["drillTypeId"] != float64(1) || steps[1].Condition["conditionTypeKey"] != "fixed.rest" ||
				*steps[1].Value != 20 || steps[0].SecondaryValueOne == nil ||
				math.Abs(*steps[0].SecondaryValueOne-wantMeters/120) > 1e-10 || steps[4].Order != 5 ||
				preview.Distance != 300 || !preview.DistanceComplete || preview.EstimatedSeconds == nil || *preview.EstimatedSeconds != 400 {
				t.Fatalf("unexpected pool preview: %+v %s", preview, preview.Payload)
			}
		})
	}
}

func TestPoolCSSAndInvalidSteps(t *testing.T) {
	draft := SwimDraft{Name: "CSS", Pool: PoolConfig{25, "meter"}, Steps: []SwimStep{
		{Kind: "interval", Distance: 100, CSSOffsetSeconds: new(-5.0)},
	}}
	preview, err := draft.Preview()
	workout := decodeWorkout(t, preview.Payload, err)
	step := workout.Segments[0].Steps[0]
	if step.SecondaryTarget["workoutTargetTypeKey"] != "swim.css.offset" || *step.SecondaryValueOne != -5 ||
		*step.SecondaryValueTwo != 0 || preview.EstimatedSeconds != nil {
		t.Fatal(string(preview.Payload))
	}
	for _, invalid := range []SwimStep{
		{Kind: "interval", Distance: 90},
		{Kind: "interval", Distance: 100, Stroke: "medley"},
		{Kind: "rest", Distance: 25},
		{Kind: "interval", Distance: 100, Repeats: 100, RestSeconds: 5},
		{Kind: "interval", Distance: 100, Seconds: 10},
		{Kind: "interval", Distance: 100, Pace: &SwimPace{120, "per_100_m"}, CSSOffsetSeconds: new(0.0)},
	} {
		draft.Steps = []SwimStep{invalid}
		if _, err := draft.Preview(); err == nil {
			t.Fatalf("invalid step accepted: %+v", invalid)
		}
	}
}
