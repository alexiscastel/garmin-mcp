package garmin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestWorkoutWriteReconcilesAfterClientFailure(t *testing.T) {
	var posts atomic.Int32
	var payload string
	var mu sync.Mutex
	client := newConnect(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.Method + " " + r.URL.Path {
		case "GET " + socialProfilePath:
			fmt.Fprint(w, `{"profileId":7}`)
		case "POST /workout-service/workout":
			posts.Add(1)
			var workout map[string]any
			if err := json.NewDecoder(r.Body).Decode(&workout); err != nil {
				t.Error(err)
			}
			payload, _ = workout["description"].(string)
			w.WriteHeader(http.StatusGatewayTimeout)
		case "GET /workout-service/workouts":
			fmt.Fprintf(w, `[{"workoutId":9007199254740997,"description":%q}]`, payload)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL)
			http.NotFound(w, r)
		}
	})
	writeTokens(t, connectTokens{AccessToken: jwtWith(t, map[string]any{"exp": testNow.AddDate(0, 0, 1).Unix()}), RefreshToken: "refresh"})
	ctx := context.Background()
	account, err := client.WorkoutAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	draft := StrengthDraft{Name: "Test", Steps: []StrengthStep{{Exercise: "Push-up", Sets: []StrengthSet{{Reps: 10}}}}}
	change, err := account.PrepareWorkout(draft)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := account.ExecuteWorkoutChange(ctx, change); err == nil || !strings.Contains(err.Error(), "reconciliation") {
		t.Fatalf("expected unknown result, got %v", err)
	}
	account, err = client.WorkoutAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	result, err := account.ExecuteWorkoutChange(ctx, change)
	if err != nil || result.Status != "reconciled" || result.WorkoutID != 9007199254740997 || posts.Load() != 1 {
		t.Fatalf("unexpected reconciliation: %+v (%v), %d posts", result, err, posts.Load())
	}
	another := *account
	another.key = "another-account"
	if _, err := another.ExecuteWorkoutChange(ctx, change); err == nil {
		t.Fatal("accepted a preview from another Garmin account")
	}
}

func TestWorkoutScheduleConcurrentRequests(t *testing.T) {
	var posts atomic.Int32
	client := newConnect(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET " + socialProfilePath:
			fmt.Fprint(w, `{"profileId":22}`)
		case "GET /workout-service/schedule/workoutScheduleByPeriod":
			if r.URL.Query().Get("startDate") != "2027-02-17" || r.URL.Query().Get("endDate") != "2027-02-17" {
				t.Errorf("bad date: %s", r.URL)
			}
			fmt.Fprint(w, "[]")
		case "POST /workout-service/schedule/10":
			posts.Add(1)
			fmt.Fprint(w, `{"workoutScheduleId":30}`)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL)
			http.NotFound(w, r)
		}
	})
	writeTokens(t, connectTokens{AccessToken: jwtWith(t, map[string]any{"exp": testNow.AddDate(0, 0, 1).Unix()}), RefreshToken: "refresh"})
	ctx := context.Background()
	account, err := client.WorkoutAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := account.PrepareSchedule(10, "2027-02-30"); err == nil {
		t.Fatal("impossible date accepted")
	}
	change, err := account.PrepareSchedule(10, "2027-02-17")
	if err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	for range 8 {
		group.Go(func() { _, _ = account.ExecuteWorkoutChange(ctx, change) })
	}
	group.Wait()
	result, err := account.ExecuteWorkoutChange(ctx, change)
	if err != nil || result.ScheduleID != 30 || posts.Load() != 1 {
		t.Fatalf("unexpected schedule: %+v (%v), %d posts", result, err, posts.Load())
	}
}
