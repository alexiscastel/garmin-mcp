package garmin

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

// WorkoutDraft describes a single-sport workout independently of Garmin's DTOs.
type WorkoutDraft struct {
	Name        string        `json:"name"`
	Sport       string        `json:"sport" jsonschema:"running or cycling"`
	Description string        `json:"description,omitempty"`
	Steps       []WorkoutStep `json:"steps"`
}

// WorkoutStep describes an executable step or a repeat block.
type WorkoutStep struct {
	Kind        string           `json:"kind" jsonschema:"warmup, cooldown, interval, recovery, rest, or repeat"`
	Description string           `json:"description,omitempty"`
	Duration    *WorkoutDuration `json:"duration,omitempty"`
	Iterations  int              `json:"iterations,omitempty"`
	Steps       []WorkoutStep    `json:"steps,omitempty"`
}

// WorkoutDuration accepts time in seconds or minutes and distance in meters,
// kilometers, miles, or yards. Open steps end on the watch's lap button.
type WorkoutDuration struct {
	Unit  string  `json:"unit" jsonschema:"seconds, minutes, meters, kilometers, miles, yards, or open"`
	Value float64 `json:"value,omitempty"`
}

type workoutEnum struct {
	id  int
	key string
}

var workoutSports = map[string]workoutEnum{
	"running": {1, "running"},
	"cycling": {2, "cycling"},
}

var workoutKinds = map[string]workoutEnum{
	"warmup":   {1, "warmup"},
	"cooldown": {2, "cooldown"},
	"interval": {3, "interval"},
	"recovery": {4, "recovery"},
	"rest":     {5, "rest"},
	"repeat":   {6, "repeat"},
}

const maxWorkoutSteps = 100

type workoutStepDTO struct {
	Type              string            `json:"type"`
	Order             int               `json:"stepOrder"`
	Kind              map[string]any    `json:"stepType"`
	Description       string            `json:"description,omitempty"`
	Condition         map[string]any    `json:"endCondition"`
	Value             *float64          `json:"endConditionValue"`
	Target            map[string]any    `json:"targetType,omitempty"`
	Iterations        int               `json:"numberOfIterations,omitempty"`
	Steps             []workoutStepDTO  `json:"workoutSteps,omitempty"`
	Category          string            `json:"category,omitempty"`
	Exercise          string            `json:"exerciseName,omitempty"`
	Weight            *float64          `json:"weightValue,omitempty"`
	WeightUnit        map[string]any    `json:"weightUnit,omitempty"`
	Stroke            map[string]any    `json:"strokeType,omitempty"`
	Equipment         map[string]any    `json:"equipmentType,omitempty"`
	Drill             map[string]any    `json:"drillType,omitempty"`
	PreferredUnit     map[string]string `json:"preferredEndConditionUnit,omitempty"`
	SecondaryTarget   map[string]any    `json:"secondaryTargetType,omitempty"`
	SecondaryValueOne *float64          `json:"secondaryTargetValueOne,omitempty"`
	SecondaryValueTwo *float64          `json:"secondaryTargetValueTwo,omitempty"`
}

// MarshalPayload validates the entire draft before returning a Garmin workout
// service payload. It performs no network or filesystem operations.
func (draft WorkoutDraft) MarshalPayload() (json.RawMessage, error) {
	sport, ok := workoutSports[draft.Sport]
	if !ok {
		return nil, fmt.Errorf("unsupported sport %q", draft.Sport)
	}
	order := 0
	steps, err := compileWorkoutSteps(draft.Steps, &order, true)
	if err != nil {
		return nil, err
	}
	return marshalWorkout(draft.Name, draft.Description, sport, sport.id, steps, nil)
}

func marshalWorkout(name, description string, sport workoutEnum, displayOrder int, steps []workoutStepDTO, pool *PoolConfig) (json.RawMessage, error) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 100 {
		return nil, fmt.Errorf("workout name must contain 1 to 100 characters")
	}
	if len(steps) == 0 || len(steps) > maxWorkoutSteps {
		return nil, fmt.Errorf("workout must have 1 to %d steps", maxWorkoutSteps)
	}
	sportType := map[string]any{"sportTypeId": sport.id, "sportTypeKey": sport.key, "displayOrder": displayOrder}
	payload := map[string]any{
		"workoutName": name,
		"description": description,
		"sportType":   sportType,
		"workoutSegments": []any{
			map[string]any{"segmentOrder": 1, "sportType": sportType, "workoutSteps": steps},
		},
	}
	if pool != nil {
		payload["poolLength"] = pool.Length
		payload["poolLengthUnit"] = map[string]string{"unitKey": pool.Unit}
	}
	return json.Marshal(payload)
}

func executableWorkoutStep(order int, kind workoutEnum, description string, condition map[string]any, value *float64) workoutStepDTO {
	return workoutStepDTO{
		Type: "ExecutableStepDTO", Order: order,
		Kind:        map[string]any{"stepTypeId": kind.id, "stepTypeKey": kind.key},
		Description: description, Condition: condition, Value: value,
		Target: map[string]any{"workoutTargetTypeId": 1, "workoutTargetTypeKey": "no.target"},
	}
}

func compileWorkoutSteps(steps []WorkoutStep, order *int, allowRepeat bool) ([]workoutStepDTO, error) {
	if len(steps) == 0 || len(steps) > maxWorkoutSteps {
		return nil, fmt.Errorf("a workout or repeat block must have 1 to 100 steps")
	}
	result := make([]workoutStepDTO, 0, len(steps))
	for _, step := range steps {
		*order += 1
		if *order > maxWorkoutSteps {
			return nil, fmt.Errorf("a workout may contain at most 100 steps including repeat blocks")
		}
		payload, err := compileWorkoutStep(step, order, allowRepeat)
		if err != nil {
			return nil, err
		}
		result = append(result, payload)
	}
	return result, nil
}

func compileWorkoutStep(step WorkoutStep, order *int, allowRepeat bool) (workoutStepDTO, error) {
	kind, ok := workoutKinds[step.Kind]
	if !ok {
		return workoutStepDTO{}, fmt.Errorf("step %d has unknown kind %q", *order, step.Kind)
	}
	payload := workoutStepDTO{
		Order:       *order,
		Kind:        map[string]any{"stepTypeId": kind.id, "stepTypeKey": kind.key},
		Description: step.Description,
	}
	if step.Kind == "repeat" {
		if !allowRepeat || step.Duration != nil || step.Iterations < 2 || step.Iterations > 99 {
			return workoutStepDTO{}, fmt.Errorf("step %d requires 2 to 99 iterations, no duration, and no nested repeats", *order)
		}
		children, err := compileWorkoutSteps(step.Steps, order, false)
		if err != nil {
			return workoutStepDTO{}, err
		}
		payload.Type = "RepeatGroupDTO"
		payload.Iterations = step.Iterations
		payload.Steps = children
		payload.Condition = workoutCondition(7, "iterations")
		payload.Value = new(float64(step.Iterations))
		return payload, nil
	}
	if step.Iterations != 0 || len(step.Steps) != 0 || step.Duration == nil {
		return workoutStepDTO{}, fmt.Errorf("step %d requires a duration and cannot have iterations or child steps", *order)
	}
	condition, value, err := step.Duration.garminCondition()
	if err != nil {
		return workoutStepDTO{}, fmt.Errorf("step %d: %w", *order, err)
	}
	return executableWorkoutStep(*order, kind, step.Description, condition, value), nil
}

func workoutCondition(id int, key string) map[string]any {
	return map[string]any{"conditionTypeId": id, "conditionTypeKey": key}
}

func (duration WorkoutDuration) garminCondition() (map[string]any, *float64, error) {
	if duration.Unit == "open" && duration.Value == 0 {
		return workoutCondition(1, "lap.button"), nil, nil
	}
	unit, ok := map[string]struct {
		factor float64
		id     int
		key    string
	}{
		"seconds":    {1, 2, "time"},
		"minutes":    {60, 2, "time"},
		"meters":     {1, 3, "distance"},
		"kilometers": {1000, 3, "distance"},
		"miles":      {1609.344, 3, "distance"},
		"yards":      {0.9144, 3, "distance"},
	}[duration.Unit]
	value := duration.Value * unit.factor
	if !ok || value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return nil, nil, fmt.Errorf("use a positive finite time or distance, or open with no value")
	}
	return workoutCondition(unit.id, unit.key), &value, nil
}
