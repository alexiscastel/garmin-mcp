# Workouts

Use a preview tool while composing a workout. Send the same typed arguments to its create tool to stage a change, then call `garmin_execute_workout_change` with the returned `confirmation_id`. Confirm the exact operation in the client. A staged preview expires after five minutes and stays bound to its MCP session and Garmin account.

## Native strength

`garmin_preview_strength_workout` and `garmin_create_strength_workout`

```json
{
  "name": "Squat and plank",
  "steps": [
    {
      "exercise": "SQUAT/BARBELL_BACK_SQUAT",
      "sets": [
        {
          "reps": 8, "warmup": true,
          "weight": {"value": 45, "unit": "lb", "basis": "total"},
          "rest_after": {"seconds": 90}
        },
        {"reps": 5, "weight": {"value": 50, "unit": "kg", "basis": "total"}}
      ]
    },
    {"exercise": "PLANK/PLANK", "sets": [{"seconds": 45, "notes": "Brace throughout"}]}
  ]
}
```

Each set becomes a discrete step. Use one of `reps`, `seconds`, or `open: true`. Omit weight for a bodyweight set. For dumbbells, use `per_implement` or `total` deliberately. The server converts the supplied quantity to grams, records your convention in the step note, and never multiplies the load. Use a standalone `rest` entry for pauses and order individual exercise blocks explicitly for supersets, circuits, or drop sets. The server limits workouts to 100 expanded steps. For unrecognized exercises, use `garmin_search_exercises` and select an exact match.

## Native pool swim

`garmin_preview_swim_workout` and `garmin_create_swim_workout`

```json
{
  "name": "Pool technique",
  "pool": {"length": 25, "unit": "yard"},
  "steps": [
    {"kind": "warmup", "distance": 100, "stroke": "freestyle"},
    {"kind": "interval", "distance": 100, "drill": "kick", "equipment": "kickboard",
     "repeats": 4, "rest_seconds": 20, "pace": {"seconds": 120, "unit": "per_100_yd"}},
    {"kind": "cooldown", "distance": 100, "stroke": "backstroke"}
  ]
}
```

Distance uses the configured pool unit and must be a whole number of pool lengths. The preview includes total known distance and estimated time when every step has enough information. Use `css_offset_seconds` for a signed offset relative to configured critical swim speed. A positive offset requests a slower pace. Metric and imperial wire payloads, pace targets, and watch display still require live verification. Fixed rest starts after an interval ends. Send-off timers, open-water workouts, and medley are currently unavailable.

## Multisport plan preview

```json
{
  "name": "Three-day block",
  "time_zone": "America/New_York",
  "days": [
    {"date": "2027-01-04", "workouts": [
      {"workout_id": 123},
      {"strength": {"name": "Core", "steps": [{"exercise": "PLANK/PLANK", "sets": [{"seconds": 30}]}]}}
    ]},
    {"date": "2027-01-05", "rest": true},
    {"date": "2027-01-06", "workouts": [
      {"swim": {"name": "Easy swim", "pool": {"length": 25, "unit": "meter"},
        "steps": [{"kind": "interval", "distance": 100}]}}
    ]}
  ]
}
```

Send this to `garmin_preview_training_plan`. It validates the plan locally, rejects repeated entries for the same workout and day, and produces stable IDs for identical drafts. To apply a plan, stage creation of each inline workout, then stage scheduling by the resulting workout library ID. Each mutation has its own approval. Set `check_calendar: true` to flag occupied dates and matching library IDs already on the Garmin schedule. The preview does not apply the plan in bulk.

## Optional live verification

1. Start a side-by-side instance and connect a client that implements form elicitation.
2. Use the examples above with names prefixed `MCP DISPOSABLE`. Review the generated payloads.
3. Stage each workout and approve it only if you want it created on the signed-in account. Read it back with `garmin_get_workout` and compare the exercise sets, pool units, and distances.
4. Stage scheduling on a disposable date, approve it, and inspect `garmin_get_scheduled_workouts`. A library ID and a schedule entry ID are different.
5. Check the actual watch after a Garmin Connect sync. If desired, remove the tests in Garmin Connect. This fork has no destructive tool.

A successful server response confirms Garmin returned an operation ID. Only inspection of the watch confirms the workout is present there.
