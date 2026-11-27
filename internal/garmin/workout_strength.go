package garmin

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
)

type Exercise struct {
	Name      string `json:"name"`
	Category  string `json:"category"`
	ID        string `json:"exercise_id"`
	Equipment string `json:"equipment"`
}

// These identifiers are a curated subset cross-referenced against the Garmin
// picker data in goosegit97/garmin-mcp. We do not bundle the harvested catalog.
var exercises = []Exercise{
	{"Barbell Back Squat", "SQUAT", "BARBELL_BACK_SQUAT", "barbell"},
	{"Barbell Bench Press", "BENCH_PRESS", "BARBELL_BENCH_PRESS", "barbell"},
	{"Barbell Deadlift", "DEADLIFT", "BARBELL_DEADLIFT", "barbell"},
	{"Barbell Row", "ROW", "BARBELL_ROW", "barbell"},
	{"Dumbbell Bench Press", "BENCH_PRESS", "DUMBBELL_BENCH_PRESS", "dumbbell"},
	{"Dumbbell Biceps Curl", "CURL", "DUMBBELL_BICEPS_CURL", "dumbbell"},
	{"Dumbbell Lunge", "LUNGE", "DUMBBELL_LUNGE", "dumbbell"},
	{"Dumbbell Row", "ROW", "DUMBBELL_ROW", "dumbbell"},
	{"Goblet Squat", "SQUAT", "GOBLET_SQUAT", ""},
	{"Kettlebell Swing", "HIP_RAISE", "KETTLEBELL_SWING", "kettlebell"},
	{"Lat Pulldown", "PULL_UP", "LAT_PULLDOWN", "cable"},
	{"Leg Press", "SQUAT", "LEG_PRESS", "machine"},
	{"Plank", "PLANK", "PLANK", "bodyweight"},
	{"Pull-up", "PULL_UP", "PULL_UP", "bodyweight"},
	{"Push-up", "PUSH_UP", "PUSH_UP", "bodyweight"},
	{"Romanian Deadlift", "DEADLIFT", "ROMANIAN_DEADLIFT", ""},
	{"Seated Cable Row", "ROW", "SEATED_CABLE_ROW", "cable"},
}

func normalizeExercise(s string) string {
	return strings.ToLower(strings.NewReplacer(" ", "", "_", "", "-", "").Replace(strings.TrimSpace(s)))
}

var exerciseAliases = map[string]string{
	"backsquat": "barbellbacksquat",
	"dbcurl":    "dumbbellbicepscurl",
	"kbswing":   "kettlebellswing",
	"rdl":       "romaniandeadlift",
}

func SearchExercises(query, category string, limit int) ([]Exercise, error) {
	needle, category := normalizeExercise(query), normalizeExercise(category)
	if needle == "" && category == "" {
		return nil, fmt.Errorf("provide an exercise query or category")
	}
	if len(needle) > 120 || limit < 0 || limit > 50 {
		return nil, fmt.Errorf("query must be at most 120 characters and limit at most 50")
	}
	if limit == 0 {
		limit = 20
	}
	if alias := exerciseAliases[needle]; alias != "" {
		needle = alias
	}

	type match struct {
		exercise Exercise
		score    int
	}
	matches := make([]match, 0, len(exercises))
	for _, exercise := range exercises {
		if category != "" && category != normalizeExercise(exercise.Category) {
			continue
		}
		name, id := normalizeExercise(exercise.Name), normalizeExercise(exercise.ID)
		switch {
		case needle == name || needle == id:
			matches = append(matches, match{exercise, 0})
		case strings.Contains(name, needle) || strings.Contains(id, needle):
			matches = append(matches, match{exercise, 1})
		case len(needle) >= 4 && exerciseDistance(name, needle) <= 2:
			matches = append(matches, match{exercise, 2})
		}
	}
	slices.SortStableFunc(matches, func(a, b match) int { return a.score - b.score })
	count := min(limit, len(matches))
	result := make([]Exercise, 0, count)
	for _, match := range matches[:count] {
		result = append(result, match.exercise)
	}
	return result, nil
}

func exerciseDistance(a, b string) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := range len(a) {
		previous := row[0]
		row[0] = i + 1
		for j := range len(b) {
			substitution := previous
			if a[i] != b[j] {
				substitution++
			}
			previous = row[j+1]
			row[j+1] = min(row[j]+1, row[j+1]+1, substitution)
		}
	}
	return row[len(b)]
}

func resolveExercise(query string) (Exercise, error) {
	category, needle, qualified := strings.Cut(query, "/")
	if !qualified {
		needle, category = category, ""
	}
	needle = normalizeExercise(needle)
	if alias := exerciseAliases[needle]; alias != "" {
		needle = alias
	}
	var candidates []Exercise
	for _, exercise := range exercises {
		if qualified && normalizeExercise(category) != normalizeExercise(exercise.Category) {
			continue
		}
		if needle == normalizeExercise(exercise.ID) || needle == normalizeExercise(exercise.Name) {
			candidates = append(candidates, exercise)
		}
	}
	switch len(candidates) {
	case 0:
		suggestions, _ := SearchExercises(needle, category, 5)
		names := make([]string, 0, len(suggestions))
		for _, match := range suggestions {
			names = append(names, match.Name)
		}
		if len(names) > 0 {
			return Exercise{}, fmt.Errorf("unknown exercise %q. Try %s", query, strings.Join(names, ", "))
		}
		return Exercise{}, fmt.Errorf("unknown exercise %q. Use garmin_search_exercises", query)
	case 1:
		return candidates[0], nil
	default:
		return Exercise{}, fmt.Errorf("ambiguous exercise %q. Use CATEGORY/EXERCISE_ID", query)
	}
}

type StrengthDraft struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Steps       []StrengthStep `json:"steps"`
}

type StrengthStep struct {
	Exercise string        `json:"exercise,omitempty" jsonschema:"Exact exercise name or CATEGORY/EXERCISE_ID. Omit for a standalone rest."`
	Sets     []StrengthSet `json:"sets,omitempty" jsonschema:"List each set in order. Each set becomes a separate Garmin step."`
	Rest     *StrengthRest `json:"rest,omitempty" jsonschema:"Standalone rest. Omit when prescribing an exercise."`
}

type StrengthSet struct {
	Reps      int             `json:"reps,omitempty"`
	Seconds   int             `json:"seconds,omitempty"`
	Open      bool            `json:"open,omitempty" jsonschema:"End the set with the lap button."`
	Warmup    bool            `json:"warmup,omitempty"`
	Weight    *StrengthWeight `json:"weight,omitempty"`
	RestAfter *StrengthRest   `json:"rest_after,omitempty"`
	Notes     string          `json:"notes,omitempty"`
}

type StrengthWeight struct {
	Value float64 `json:"value"`
	Unit  string  `json:"unit" jsonschema:"kg or lb"`
	Basis string  `json:"basis" jsonschema:"total or per_implement. The number is stored as supplied after unit conversion, with the basis recorded in the step note."`
}

type StrengthRest struct {
	Seconds int `json:"seconds,omitempty" jsonschema:"Zero uses the lap button."`
}

func (draft StrengthDraft) MarshalPayload() (json.RawMessage, error) {
	var steps []workoutStepDTO
	for i, block := range draft.Steps {
		var err error
		steps, err = appendStrengthBlock(steps, block)
		if err != nil {
			return nil, fmt.Errorf("strength block %d: %w", i+1, err)
		}
	}
	return marshalWorkout(draft.Name, draft.Description, workoutEnum{5, "strength_training"}, 5, steps, nil)
}

func appendStrengthBlock(steps []workoutStepDTO, block StrengthStep) ([]workoutStepDTO, error) {
	if block.Rest != nil {
		if block.Exercise != "" || len(block.Sets) != 0 {
			return nil, fmt.Errorf("standalone rest cannot also prescribe an exercise or sets")
		}
		return appendStrengthRest(steps, *block.Rest)
	}
	if len(block.Sets) == 0 || len(steps)+len(block.Sets) > maxWorkoutSteps {
		return nil, fmt.Errorf("provide sets within the %d-step workout limit", maxWorkoutSteps)
	}
	exercise, err := resolveExercise(block.Exercise)
	if err != nil {
		return nil, err
	}
	for i, set := range block.Sets {
		step, err := compileStrengthSet(len(steps)+1, exercise, set)
		if err != nil {
			return nil, fmt.Errorf("set %d: %w", i+1, err)
		}
		steps = append(steps, step)
		if set.RestAfter != nil {
			steps, err = appendStrengthRest(steps, *set.RestAfter)
			if err != nil {
				return nil, err
			}
		}
		if len(steps) > maxWorkoutSteps {
			return nil, fmt.Errorf("workout exceeds %d expanded steps", maxWorkoutSteps)
		}
	}
	return steps, nil
}

func compileStrengthSet(order int, exercise Exercise, set StrengthSet) (workoutStepDTO, error) {
	if set.Reps < 0 || set.Seconds < 0 || set.Reps > 999 || set.Seconds > 3600 {
		return workoutStepDTO{}, fmt.Errorf("use at most 999 reps or 3600 seconds per set")
	}
	var condition map[string]any
	var value *float64
	switch {
	case set.Reps > 0 && set.Seconds == 0 && !set.Open:
		condition, value = workoutCondition(10, "reps"), new(float64(set.Reps))
	case set.Seconds > 0 && set.Reps == 0 && !set.Open:
		condition, value = workoutCondition(2, "time"), new(float64(set.Seconds))
	case set.Open && set.Reps == 0 && set.Seconds == 0:
		condition, value = workoutCondition(1, "lap.button"), new(0.0)
	default:
		return workoutStepDTO{}, fmt.Errorf("specify exactly one of reps, seconds, or open")
	}
	kind := workoutKinds["interval"]
	if set.Warmup {
		kind = workoutKinds["warmup"]
	}
	step := executableWorkoutStep(order, kind, set.Notes, condition, value)
	step.Category, step.Exercise = exercise.Category, exercise.ID
	if set.Weight != nil {
		grams, err := set.Weight.grams()
		if err != nil {
			return workoutStepDTO{}, err
		}
		step.Weight = &grams
		step.WeightUnit = map[string]any{"unitId": 8, "unitKey": "kilogram", "factor": 1000}
		basis := "total"
		if set.Weight.Basis == "per_implement" {
			basis = "per implement"
		}
		step.Description = strings.TrimSpace(fmt.Sprintf("Load %.6g %s %s. %s", set.Weight.Value, set.Weight.Unit, basis, set.Notes))
	}
	return step, nil
}

func (weight StrengthWeight) grams() (float64, error) {
	if weight.Value <= 0 || math.IsNaN(weight.Value) || math.IsInf(weight.Value, 0) || weight.Value > 2500 {
		return 0, fmt.Errorf("weight must be positive and at most 2500 in the supplied unit")
	}
	if weight.Basis != "total" && weight.Basis != "per_implement" {
		return 0, fmt.Errorf("weight basis must be total or per_implement")
	}
	switch weight.Unit {
	case "kg":
		return weight.Value * 1000, nil
	case "lb":
		return weight.Value * 453.59237, nil
	default:
		return 0, fmt.Errorf("weight unit must be kg or lb")
	}
}

func appendStrengthRest(steps []workoutStepDTO, rest StrengthRest) ([]workoutStepDTO, error) {
	if len(steps) >= maxWorkoutSteps || rest.Seconds < 0 || rest.Seconds > 3600 {
		return nil, fmt.Errorf("rest requires 0 to 3600 seconds and space within the step limit")
	}
	condition := workoutCondition(1, "lap.button")
	if rest.Seconds > 0 {
		condition = workoutCondition(2, "time")
	}
	return append(steps, executableWorkoutStep(len(steps)+1, workoutKinds["rest"], "", condition, new(float64(rest.Seconds)))), nil
}
