package garmin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// WorkoutAccount binds a resolved account and each operation to the same access
// token. A mutation never triggers an automatic token refresh or HTTP retry.
type WorkoutAccount struct {
	client *ConnectClient
	token  string
	key    string
}

func (c *ConnectClient) WorkoutAccount(ctx context.Context) (*WorkoutAccount, error) {
	token, err := c.auth.Token(ctx, "")
	if err != nil {
		return nil, err
	}
	body, err := c.send(ctx, http.MethodGet, socialProfilePath, nil, nil, token)
	if err != nil {
		return nil, fmt.Errorf("could not verify Garmin account before writing")
	}
	value, err := decodeJSON(body, http.MethodGet, socialProfilePath)
	if err != nil {
		return nil, err
	}
	profile, _ := value.(map[string]any)
	switch id := profile["profileId"].(type) {
	case json.Number:
		return &WorkoutAccount{c, token, digestParts(c.hosts.API, id.String())}, nil
	case string:
		if id != "" {
			return &WorkoutAccount{c, token, digestParts(c.hosts.API, id)}, nil
		}
	}
	return nil, fmt.Errorf("Garmin did not identify the signed-in account")
}

func digestParts(parts ...string) string {
	hash := sha256.New()
	for _, part := range parts {
		fmt.Fprintf(hash, "%d:%s", len(part), part)
	}
	return hex.EncodeToString(hash.Sum(nil))
}

type WorkoutChange struct {
	kind      string
	account   string
	key       string
	payload   json.RawMessage
	workoutID int64
	date      string
	marker    string
	name      string
}

func (change WorkoutChange) Payload() json.RawMessage { return change.payload }

func (change WorkoutChange) Summary() string {
	if change.kind == "schedule" {
		return fmt.Sprintf("Schedule Garmin workout %d on %s", change.workoutID, change.date)
	}
	return fmt.Sprintf("Create Garmin workout %q", change.name)
}

func (a *WorkoutAccount) PrepareWorkout(draft interface {
	MarshalPayload() (json.RawMessage, error)
}) (WorkoutChange, error) {
	data, err := draft.MarshalPayload()
	if err != nil {
		return WorkoutChange{}, err
	}
	if len(data) > 24<<10 {
		return WorkoutChange{}, fmt.Errorf("workout payload exceeds 24 KiB")
	}
	var workout map[string]json.RawMessage
	if err := json.Unmarshal(data, &workout); err != nil {
		return WorkoutChange{}, err
	}
	var name, description string
	if err := json.Unmarshal(workout["workoutName"], &name); err != nil {
		return WorkoutChange{}, err
	}
	if raw := workout["description"]; raw != nil {
		if err := json.Unmarshal(raw, &description); err != nil {
			return WorkoutChange{}, err
		}
	}
	key := digestParts(a.key, "create", string(data))
	marker := "[garmin-mcp:" + key[:24] + "]"
	if description != "" {
		description += "\n"
	}
	workout["description"], err = json.Marshal(description + marker)
	if err != nil {
		return WorkoutChange{}, err
	}
	payload, err := json.Marshal(workout)
	return WorkoutChange{kind: "create", account: a.key, key: key, payload: payload, marker: marker, name: name}, err
}

func (a *WorkoutAccount) PrepareSchedule(workoutID int64, date string) (WorkoutChange, error) {
	id, err := positiveID("workout_id", workoutID)
	if err != nil {
		return WorkoutChange{}, err
	}
	day, err := time.Parse(time.DateOnly, date)
	if err != nil || day.Year() < 1 || day.Format(time.DateOnly) != date {
		return WorkoutChange{}, fmt.Errorf("date must use YYYY-MM-DD and be a valid calendar day")
	}
	payload, err := json.Marshal(map[string]string{"date": date})
	return WorkoutChange{kind: "schedule", account: a.key, key: digestParts(a.key, "schedule", id, date), payload: payload, workoutID: workoutID, date: date}, err
}

type WorkoutChangeResult struct {
	Operation  string    `json:"operation"`
	Status     string    `json:"status"`
	Time       time.Time `json:"timestamp"`
	WorkoutID  int64     `json:"workout_id,omitempty"`
	ScheduleID int64     `json:"schedule_id,omitempty"`
}

func (a *WorkoutAccount) ExecuteWorkoutChange(ctx context.Context, change WorkoutChange) (WorkoutChangeResult, error) {
	if change.key == "" || change.account != a.key {
		return WorkoutChangeResult{}, fmt.Errorf("Garmin account changed. Request a new preview")
	}
	if err := ctx.Err(); err != nil {
		return WorkoutChangeResult{}, err
	}
	dir, err := configDir()
	if err != nil {
		return WorkoutChangeResult{}, err
	}
	path := filepath.Join(dir, "workout-operations", change.key+".json")
	result := WorkoutChangeResult{Operation: change.kind, Status: "outcome_unknown", Time: time.Now().UTC(), WorkoutID: change.workoutID}

	// Schedule entries may have originated outside this server. Check before
	// claiming the operation, and use the exclusive claim to resolve races
	// between instances sharing the persisted state.
	if change.kind == "schedule" {
		scheduleID, err := a.findSchedule(ctx, change)
		if err != nil {
			return WorkoutChangeResult{}, err
		}
		if scheduleID > 0 {
			result.Status, result.ScheduleID = "already_scheduled", scheduleID
			return result, nil
		}
	}
	pending, err := json.Marshal(result)
	if err != nil {
		return WorkoutChangeResult{}, err
	}
	if err := placeFile(path, pending, 0o700, os.Link); err != nil {
		if errors.Is(err, os.ErrExist) {
			return a.recoverWorkoutChange(ctx, change, path)
		}
		return WorkoutChangeResult{}, fmt.Errorf("could not persist workout write record: %w", err)
	}

	// On the Linux deployment, make the exclusive claim durable before
	// sending. The journal directory can be newly created on this attempt.
	if runtime.GOOS == "linux" {
		for _, dir := range []string{dir, filepath.Dir(path)} {
			if err := syncWorkoutDir(dir); err != nil {
				return WorkoutChangeResult{}, fmt.Errorf("could not sync workout write record: %w", err)
			}
		}
	}

	endpoint := "/workout-service/workout"
	if change.kind == "schedule" {
		endpoint = fmt.Sprintf("/workout-service/schedule/%d", change.workoutID)
	}
	// Disable redirect following for mutations, including 307/308 redirects
	// that would otherwise repeat the request body.
	client := *a.client.httpClient
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	writer := ConnectClient{hosts: a.client.hosts, httpClient: &client, auth: a.client.auth}
	body, sendErr := writer.send(ctx, http.MethodPost, endpoint, nil, change.payload, a.token)
	if sendErr != nil {
		var status *HTTPError
		if errors.As(sendErr, &status) {
			return result, fmt.Errorf("Garmin returned HTTP %d. The operation is held for reconciliation", status.StatusCode)
		}
		return result, fmt.Errorf("Garmin write outcome is unknown. The operation is held for reconciliation")
	}
	data, err := decodeJSON(body, http.MethodPost, endpoint)
	if err == nil {
		row, _ := data.(map[string]any)
		if change.kind == "create" {
			result.WorkoutID = exactID(row["workoutId"])
		} else {
			result.ScheduleID = scheduleEntryID(row)
		}
	}
	if (change.kind == "create" && result.WorkoutID == 0) || (change.kind == "schedule" && result.ScheduleID == 0) {
		return result, fmt.Errorf("Garmin returned no operation ID. The operation is held for reconciliation")
	}
	result.Status = "applied"
	return result, persistWorkoutResult(path, result)
}

func syncWorkoutDir(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func persistWorkoutResult(path string, result WorkoutChangeResult) error {
	data, err := json.Marshal(result)
	if err != nil {
		return err
	}
	if err := replaceFile(path, data, 0o700); err != nil {
		return fmt.Errorf("could not save Garmin's result. The original write record is held for reconciliation: %w", err)
	}
	return nil
}

func (a *WorkoutAccount) recoverWorkoutChange(ctx context.Context, change WorkoutChange, path string) (WorkoutChangeResult, error) {
	var result WorkoutChangeResult
	record, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(record, &result) != nil {
		return result, fmt.Errorf("could not read the existing workout write record. No write was sent")
	}
	if result.Status == "applied" || result.Status == "reconciled" {
		return result, nil
	}
	if change.kind == "create" {
		result.WorkoutID, err = a.findCreatedWorkout(ctx, change.marker)
	} else {
		result.ScheduleID, err = a.findSchedule(ctx, change)
	}
	if err != nil || (result.WorkoutID == 0 && change.kind == "create") ||
		(result.ScheduleID == 0 && change.kind == "schedule") {
		return result, fmt.Errorf("previous attempt is pending or could not be reconciled. No write was resent")
	}
	result.Status = "reconciled"
	return result, persistWorkoutResult(path, result)
}

func (a *WorkoutAccount) findCreatedWorkout(ctx context.Context, marker string) (int64, error) {
	const pageSize = 50
	for offset := 0; offset < 500; offset += pageSize {
		query := url.Values{"start": {fmt.Sprint(offset)}, "limit": {fmt.Sprint(pageSize)}}
		rows, err := a.readRows(ctx, "/workout-service/workouts", query)
		if err != nil {
			return 0, err
		}
		for _, row := range rows {
			item, _ := row.(map[string]any)
			description, _ := item["description"].(string)
			if strings.HasSuffix(description, marker) {
				return exactID(item["workoutId"]), nil
			}
		}
		if len(rows) < pageSize {
			break
		}
	}
	return 0, nil
}

func (a *WorkoutAccount) findSchedule(ctx context.Context, change WorkoutChange) (int64, error) {
	rows, err := a.readRows(ctx, "/workout-service/schedule/workoutScheduleByPeriod",
		url.Values{"startDate": {change.date}, "endDate": {change.date}})
	if err != nil {
		return 0, err
	}
	for _, row := range rows {
		item, _ := row.(map[string]any)
		if exactID(item["workoutId"]) == change.workoutID {
			id := scheduleEntryID(item)
			if id == 0 {
				return 0, fmt.Errorf("Garmin already lists this workout on that date without a schedule ID")
			}
			return id, nil
		}
	}
	return 0, nil
}

func (a *WorkoutAccount) readRows(ctx context.Context, path string, query url.Values) ([]any, error) {
	body, err := a.client.send(ctx, http.MethodGet, path, query, nil, a.token)
	if err != nil {
		return nil, fmt.Errorf("could not read Garmin workout state")
	}
	value, err := decodeJSON(body, http.MethodGet, path)
	if err != nil {
		return nil, err
	}
	rows, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("unexpected Garmin workout response")
	}
	return rows, nil
}

func scheduleEntryID(row map[string]any) int64 {
	for _, key := range []string{"workoutScheduleId", "scheduledWorkoutId"} {
		if id := exactID(row[key]); id > 0 {
			return id
		}
	}
	return 0
}

func exactID(value any) int64 {
	switch value := value.(type) {
	case json.Number:
		n, _ := value.Int64()
		return max(0, n)
	case string:
		n, _ := json.Number(value).Int64()
		return max(0, n)
	default:
		return 0
	}
}
