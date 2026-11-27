package server

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/re3turn/garmin-mcp/internal/garmin"
)

type trainingPlanDraft struct {
	Name          string            `json:"name"`
	TimeZone      string            `json:"time_zone,omitempty" jsonschema:"IANA time zone. Defaults to America/New_York."`
	Days          []trainingPlanDay `json:"days"`
	CheckCalendar bool              `json:"check_calendar,omitempty" jsonschema:"Read Garmin scheduled workouts across this plan to flag occupied dates and matching existing workouts."`
}

type trainingPlanDay struct {
	Date     string                `json:"date" jsonschema:"Garmin calendar date YYYY-MM-DD."`
	Rest     bool                  `json:"rest,omitempty"`
	Workouts []trainingPlanWorkout `json:"workouts,omitempty"`
}

type trainingPlanWorkout struct {
	WorkoutID int64                 `json:"workout_id,omitempty" jsonschema:"An existing Garmin workout library ID, available for any sport."`
	Strength  *garmin.StrengthDraft `json:"strength,omitempty"`
	Swim      *garmin.SwimDraft     `json:"swim,omitempty"`
}

type plannedWorkout struct {
	WorkoutID        int64           `json:"workout_id,omitempty"`
	DraftID          string          `json:"draft_id,omitempty"`
	Payload          json.RawMessage `json:"payload,omitempty"`
	AlreadyScheduled bool            `json:"already_scheduled,omitempty"`
}

type plannedDay struct {
	Date            string           `json:"date"`
	Rest            bool             `json:"rest"`
	Workouts        []plannedWorkout `json:"workouts,omitempty"`
	ExistingEntries int              `json:"existing_schedule_entries"`
}

type trainingPlanPreview struct {
	Name            string       `json:"name"`
	TimeZone        string       `json:"time_zone"`
	Days            []plannedDay `json:"days"`
	CalendarChecked bool         `json:"calendar_checked"`
}

func (s *Server) previewTrainingPlan(ctx context.Context, draft trainingPlanDraft) (any, error) {
	preview, err := validateTrainingPlan(draft)
	if err != nil || !draft.CheckCalendar {
		return preview, err
	}
	first, last := preview.Days[0].Date, preview.Days[0].Date
	for _, day := range preview.Days[1:] {
		first, last = min(first, day.Date), max(last, day.Date)
	}
	start, _ := time.Parse(time.DateOnly, first)
	end, _ := time.Parse(time.DateOnly, last)
	if end.After(start.AddDate(0, 0, 89)) {
		return nil, fmt.Errorf("calendar checks support a maximum span of 90 days")
	}
	value, err := s.connect.ScheduledWorkouts(ctx, start, end)
	if err != nil {
		return nil, err
	}
	rows, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("Garmin did not return a scheduled-workout list")
	}
	scheduled := make(map[string][]int64)
	for _, row := range rows {
		entry, _ := row.(map[string]any)
		date, _ := entry["scheduleDate"].(string)
		if len(date) < len(time.DateOnly) || entry["isRestDay"] == true {
			continue
		}
		date = date[:len(time.DateOnly)]
		var id int64
		switch raw := entry["workoutId"].(type) {
		case json.Number:
			id, _ = raw.Int64()
		case string:
			id, _ = strconv.ParseInt(raw, 10, 64)
		}
		scheduled[date] = append(scheduled[date], id)
	}
	for i := range preview.Days {
		day := &preview.Days[i]
		ids := scheduled[day.Date]
		day.ExistingEntries = len(ids)
		for j := range day.Workouts {
			workout := &day.Workouts[j]
			for _, id := range ids {
				if workout.WorkoutID > 0 && workout.WorkoutID == id {
					workout.AlreadyScheduled = true
					break
				}
			}
		}
	}
	preview.CalendarChecked = true
	return preview, nil
}

func validateTrainingPlan(draft trainingPlanDraft) (trainingPlanPreview, error) {
	if strings.TrimSpace(draft.Name) == "" || len(draft.Days) == 0 || len(draft.Days) > 90 {
		return trainingPlanPreview{}, fmt.Errorf("a named plan requires 1 to 90 dated entries")
	}
	zone := draft.TimeZone
	if zone == "" {
		zone = "America/New_York"
	}
	if _, err := time.LoadLocation(zone); err != nil || zone == "Local" {
		return trainingPlanPreview{}, fmt.Errorf("use a named IANA time zone")
	}
	seenDays := make(map[string]bool)
	days := make([]plannedDay, 0, len(draft.Days))
	count := 0
	for _, day := range draft.Days {
		parsed, err := time.Parse(time.DateOnly, day.Date)
		if err != nil || parsed.Year() < 1 || parsed.Format(time.DateOnly) != day.Date || seenDays[day.Date] {
			return trainingPlanPreview{}, fmt.Errorf("each entry needs a unique calendar day in YYYY-MM-DD")
		}
		if day.Rest == (len(day.Workouts) > 0) {
			return trainingPlanPreview{}, fmt.Errorf("%s needs either a rest day or one or more workouts", day.Date)
		}
		count += len(day.Workouts)
		if count > 40 {
			return trainingPlanPreview{}, fmt.Errorf("a plan can preview up to 40 workouts")
		}
		seenDays[day.Date] = true
		planned := plannedDay{Date: day.Date, Rest: day.Rest}
		seenWorkouts := make(map[string]bool)
		for _, workout := range day.Workouts {
			entry, err := workout.preview()
			if err != nil {
				return trainingPlanPreview{}, fmt.Errorf("%s: %w", day.Date, err)
			}
			key := fmt.Sprintf("%d:%s", entry.WorkoutID, entry.DraftID)
			if seenWorkouts[key] {
				return trainingPlanPreview{}, fmt.Errorf("%s repeats the same workout", day.Date)
			}
			seenWorkouts[key] = true
			planned.Workouts = append(planned.Workouts, entry)
		}
		days = append(days, planned)
	}
	return trainingPlanPreview{Name: draft.Name, TimeZone: zone, Days: days}, nil
}

func (workout trainingPlanWorkout) preview() (plannedWorkout, error) {
	if workout.WorkoutID > 0 && workout.Strength == nil && workout.Swim == nil {
		return plannedWorkout{WorkoutID: workout.WorkoutID}, nil
	}
	if workout.WorkoutID != 0 || (workout.Strength == nil) == (workout.Swim == nil) {
		return plannedWorkout{}, fmt.Errorf("provide exactly one workout library ID, strength draft, or swim draft")
	}
	var draft workoutDraft = workout.Strength
	if workout.Swim != nil {
		draft = workout.Swim
	}
	payload, err := draft.MarshalPayload()
	if err != nil {
		return plannedWorkout{}, err
	}
	if len(payload) > 24<<10 {
		return plannedWorkout{}, fmt.Errorf("workout payload exceeds 24 KiB")
	}
	return plannedWorkout{DraftID: fmt.Sprintf("%x", sha256.Sum256(payload)), Payload: payload}, nil
}
