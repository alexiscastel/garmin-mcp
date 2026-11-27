package garmin

import (
	"encoding/json"
	"fmt"
	"math"
)

const metersPerYard = 0.9144

type PoolConfig struct {
	Length float64 `json:"length"`
	Unit   string  `json:"unit" jsonschema:"meter or yard"`
}

type SwimDraft struct {
	Name        string     `json:"name"`
	Description string     `json:"description,omitempty"`
	Pool        PoolConfig `json:"pool"`
	Steps       []SwimStep `json:"steps"`
}

type SwimStep struct {
	Kind             string    `json:"kind" jsonschema:"warmup, interval, recovery, cooldown, or rest"`
	Distance         float64   `json:"distance,omitempty" jsonschema:"Distance in the pool's configured unit, in whole pool lengths."`
	Seconds          int       `json:"seconds,omitempty"`
	Stroke           string    `json:"stroke,omitempty" jsonschema:"freestyle, backstroke, breaststroke, butterfly, or any"`
	Drill            string    `json:"drill,omitempty" jsonschema:"kick, pull, or drill"`
	Equipment        string    `json:"equipment,omitempty" jsonschema:"fins, kickboard, paddles, pull_buoy, or snorkel"`
	Repeats          int       `json:"repeats,omitempty" jsonschema:"Identical swim intervals, expanded in order. Zero defaults to one."`
	RestSeconds      int       `json:"rest_seconds,omitempty" jsonschema:"Fixed rest between repeats. Zero omits inter-interval rest."`
	Pace             *SwimPace `json:"pace,omitempty"`
	CSSOffsetSeconds *float64  `json:"css_offset_seconds,omitempty" jsonschema:"Signed relative pace offset from critical swim speed. Positive is slower."`
	Notes            string    `json:"notes,omitempty"`
}

type SwimPace struct {
	Seconds float64 `json:"seconds"`
	Unit    string  `json:"unit" jsonschema:"per_100_m or per_100_yd"`
}

type SwimPreview struct {
	Payload          json.RawMessage `json:"payload"`
	Distance         float64         `json:"known_distance"`
	DistanceUnit     string          `json:"distance_unit"`
	DistanceComplete bool            `json:"distance_complete"`
	EstimatedSeconds *int            `json:"estimated_seconds,omitempty"`
}

var swimStrokes = map[string]workoutEnum{
	"any":          {1, "any_stroke"},
	"backstroke":   {2, "backstroke"},
	"breaststroke": {3, "breaststroke"},
	"butterfly":    {5, "fly"},
	"freestyle":    {6, "free"},
}
var swimEquipment = map[string]workoutEnum{
	"fins":      {1, "fins"},
	"kickboard": {2, "kickboard"},
	"paddles":   {3, "paddles"},
	"pull_buoy": {4, "pull_buoy"},
	"snorkel":   {5, "snorkel"},
}
var swimDrills = map[string]workoutEnum{
	"kick":  {1, "kick"},
	"pull":  {2, "pull"},
	"drill": {3, "drill"},
}

func (draft SwimDraft) MarshalPayload() (json.RawMessage, error) {
	preview, err := draft.Preview()
	return preview.Payload, err
}

func (draft SwimDraft) Preview() (SwimPreview, error) {
	pool := draft.Pool
	factor := 1.0
	switch pool.Unit {
	case "meter":
	case "yard":
		factor = metersPerYard
	default:
		return SwimPreview{}, fmt.Errorf("pool unit must be meter or yard")
	}
	if pool.Length < 10 || pool.Length > 150 || math.IsNaN(pool.Length) {
		return SwimPreview{}, fmt.Errorf("pool length must be from 10 to 150 in the specified unit")
	}
	if len(draft.Steps) > maxWorkoutSteps {
		return SwimPreview{}, fmt.Errorf("pool workout exceeds %d steps", maxWorkoutSteps)
	}

	var steps []workoutStepDTO
	preview := SwimPreview{DistanceUnit: pool.Unit, DistanceComplete: true}
	totalTime, completeTime := 0.0, true
	for i, spec := range draft.Steps {
		step, seconds, err := compileSwimStep(spec, pool, factor)
		if err != nil {
			return SwimPreview{}, fmt.Errorf("swim step %d: %w", i+1, err)
		}
		repeats := max(1, spec.Repeats)
		for rep := 0; rep < repeats; rep++ {
			step.Order = len(steps) + 1
			steps = append(steps, step)
			if spec.RestSeconds > 0 && rep+1 < repeats {
				steps = append(steps, swimRestStep(len(steps)+1, spec.RestSeconds, ""))
			}
			if len(steps) > maxWorkoutSteps {
				return SwimPreview{}, fmt.Errorf("pool workout exceeds %d expanded steps", maxWorkoutSteps)
			}
		}
		preview.Distance += spec.Distance * float64(repeats)
		if spec.Kind != "rest" && spec.Distance == 0 {
			preview.DistanceComplete = false
		}
		totalTime += seconds*float64(repeats) + float64(spec.RestSeconds*(repeats-1))
		completeTime = completeTime && seconds > 0
	}
	if completeTime {
		preview.EstimatedSeconds = new(int(math.Round(totalTime)))
	}
	payload, err := marshalWorkout(draft.Name, draft.Description, workoutEnum{4, "swimming"}, 3, steps, &pool)
	if err != nil {
		return SwimPreview{}, err
	}
	preview.Payload = payload
	return preview, nil
}

func compileSwimStep(spec SwimStep, pool PoolConfig, factor float64) (workoutStepDTO, float64, error) {
	if spec.Repeats < 0 || spec.Repeats > maxWorkoutSteps || spec.RestSeconds < 0 || spec.RestSeconds > 3600 ||
		spec.Seconds < 0 || spec.Seconds > 3600 {
		return workoutStepDTO{}, 0, fmt.Errorf("repeat count or duration out of range")
	}
	if spec.Kind == "rest" {
		if spec.Distance != 0 || spec.Repeats > 1 || spec.RestSeconds != 0 || spec.Pace != nil ||
			spec.CSSOffsetSeconds != nil || spec.Stroke != "" || spec.Drill != "" || spec.Equipment != "" {
			return workoutStepDTO{}, 0, fmt.Errorf("a rest accepts only seconds and notes")
		}
		return swimRestStep(0, spec.Seconds, spec.Notes), float64(spec.Seconds), nil
	}
	kind, ok := workoutKinds[spec.Kind]
	if !ok || spec.Kind == "repeat" {
		return workoutStepDTO{}, 0, fmt.Errorf("unknown pool step kind %q", spec.Kind)
	}
	if spec.Kind == "interval" && spec.Drill == "" {
		kind = workoutEnum{8, "main"}
	}
	if (spec.Distance > 0) == (spec.Seconds > 0) || spec.Distance < 0 || spec.Distance > 20000 || math.IsNaN(spec.Distance) {
		return workoutStepDTO{}, 0, fmt.Errorf("specify either a positive distance up to 20000 pool units or a positive duration")
	}
	if spec.RestSeconds > 0 && spec.Repeats <= 1 {
		return workoutStepDTO{}, 0, fmt.Errorf("rest_seconds requires multiple repeats. Use a standalone rest otherwise")
	}
	seconds := float64(spec.Seconds)
	step := executableWorkoutStep(0, kind, spec.Notes, workoutCondition(2, "time"), &seconds)
	if spec.Distance > 0 {
		lengths := spec.Distance / pool.Length
		if lengths < 1 || math.Abs(lengths-math.Round(lengths)) > 1e-8 {
			return workoutStepDTO{}, 0, fmt.Errorf("distance must be a whole multiple of the configured pool length")
		}
		step.Condition = workoutCondition(3, "distance")
		step.Value = new(math.Round(spec.Distance*factor*1e6) / 1e6)
		step.PreferredUnit = map[string]string{"unitKey": pool.Unit}
	}

	var err error
	if step.Stroke, err = swimEnum(spec.Stroke, "stroke", swimStrokes); err != nil {
		return workoutStepDTO{}, 0, err
	}
	if step.Equipment, err = swimEnum(spec.Equipment, "equipment", swimEquipment); err != nil {
		return workoutStepDTO{}, 0, err
	}
	if step.Equipment == nil {
		step.Equipment = noSwimEquipment()
	}
	if step.Drill, err = swimEnum(spec.Drill, "drill", swimDrills); err != nil {
		return workoutStepDTO{}, 0, err
	}

	switch {
	case spec.Pace != nil && spec.CSSOffsetSeconds != nil:
		return workoutStepDTO{}, 0, fmt.Errorf("choose either absolute pace or CSS offset")
	case spec.Pace != nil:
		speed, err := spec.Pace.metersPerSecond()
		if err != nil {
			return workoutStepDTO{}, 0, err
		}
		step.SecondaryTarget = map[string]any{"workoutTargetTypeId": 6, "workoutTargetTypeKey": "pace.zone"}
		step.SecondaryValueOne = &speed
		if spec.Distance > 0 {
			seconds = spec.Distance * factor / speed
		}
	case spec.CSSOffsetSeconds != nil:
		offset := *spec.CSSOffsetSeconds
		if math.IsNaN(offset) || math.Abs(offset) > 120 {
			return workoutStepDTO{}, 0, fmt.Errorf("CSS offset must be between -120 and 120 seconds")
		}
		step.SecondaryTarget = map[string]any{"workoutTargetTypeId": 17, "workoutTargetTypeKey": "swim.css.offset"}
		step.SecondaryValueOne, step.SecondaryValueTwo = &offset, new(0.0)
	}
	return step, seconds, nil
}

func (pace SwimPace) metersPerSecond() (float64, error) {
	if pace.Seconds < 10 || pace.Seconds > 1200 || math.IsNaN(pace.Seconds) {
		return 0, fmt.Errorf("pace must be from 10 to 1200 seconds per 100 m or yd")
	}
	switch pace.Unit {
	case "per_100_m":
		return 100 / pace.Seconds, nil
	case "per_100_yd":
		return 100 * metersPerYard / pace.Seconds, nil
	default:
		return 0, fmt.Errorf("pace unit must be per_100_m or per_100_yd")
	}
}

func swimEnum(key, prefix string, values map[string]workoutEnum) (map[string]any, error) {
	if key == "" {
		return nil, nil
	}
	val, ok := values[key]
	if !ok {
		return nil, fmt.Errorf("unsupported pool %s %q", prefix, key)
	}
	return map[string]any{prefix + "TypeId": val.id, prefix + "TypeKey": val.key, "displayOrder": val.id}, nil
}

func noSwimEquipment() map[string]any {
	return map[string]any{"equipmentTypeId": nil, "equipmentTypeKey": nil, "displayOrder": nil}
}

func swimRestStep(order, seconds int, notes string) workoutStepDTO {
	condition := workoutCondition(1, "lap.button")
	if seconds > 0 {
		condition = workoutCondition(8, "fixed.rest")
	}
	step := executableWorkoutStep(order, workoutKinds["rest"], notes, condition, new(float64(seconds)))
	step.Equipment = noSwimEquipment()
	return step
}
