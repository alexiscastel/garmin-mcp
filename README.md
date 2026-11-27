# Garmin MCP

A self-hosted Go MCP server for Garmin Connect on Linux, Windows, and macOS. This fork adds typed workout previews, native strength and pool-swim workout drafts, and approved workout creation and scheduling. It supports stdio and Streamable HTTP.

Garmin Connect tools are enabled by default. Workout mutations require a compatible MCP client's user approval. HTTP clients need authentication to use mutation tools. Use `serve --read-only` to disable them or `serve --no-unofficial` for Personal API tools only.

See [capability status](CAPABILITIES.md), [architecture](ARCHITECTURE.md), and [changes](CHANGELOG.md).

## Install from this fork

### Native

Use Go 1.27.3 or the version specified in [go.mod](go.mod).

```sh
git clone https://github.com/alexiscastel/garmin-mcp.git
cd garmin-mcp
go build -mod=readonly -o ./garmin-mcp ./cmd/garmin-mcp
./garmin-mcp auth
./garmin-mcp doctor
```

Set the MCP client's stdio command to the absolute path of the binary and use `serve` as its argument. Use `garmin-mcp auth --official` if you also need Personal API tools. [Authentication](docs/AUTHENTICATION.md)

### Docker on Ubuntu or CasaOS

Clone this fork, create the deployment token, and launch the stack using the [installation and migration commands](docs/DEPLOYMENT.md). The container runs as UID 10001 and stores Garmin sign-in state and workout operation records in a named volume.

The HTTP endpoint is `/mcp`. Remote use requires HTTPS and MCP authentication. ChatGPT connections that require OAuth need a compatible gateway. See [remote MCP setup](docs/DEPLOYMENT.md#remote-mcp-and-chatgpt).

## Workouts and plans

Ask for a preview before requesting a write. For example, “Preview three sets of five barbell back squats with 90 seconds of rest,” or “Build a swim with four 100-yard intervals in a 25-yard pool.”

[Workout examples, a mixed plan, and the optional live-check procedure](docs/WORKOUTS.md)

### Preview and write tools

| Tool | What it does |
| --- | --- |
| `garmin_preview_workout` | Validate and preview running or cycling steps and repeats |
| `garmin_preview_strength_workout` | Validate exercise identifiers and expand separately prescribed sets |
| `garmin_preview_swim_workout` | Validate pool lengths, units, strokes, drills, and rest |
| `garmin_preview_training_plan` | Validate a dated mix of inline strength and swim drafts, rest days, and existing workouts |
| `garmin_search_exercises` | Search the curated Garmin exercise list by name, alias, ID, or category |
| `garmin_workout_capabilities` | Discover draft sports and the current write setting |
| `garmin_create_workout` | Stage running or cycling workout creation |
| `garmin_create_strength_workout` | Stage strength workout creation |
| `garmin_create_swim_workout` | Stage pool workout creation |
| `garmin_schedule_workout` | Stage scheduling an existing workout by library ID and date |
| `garmin_execute_workout_change` | Ask the user to approve one staged operation and execute it |

### Garmin Connect read tools

These tools use the Garmin Connect sign-in. Calendar dates use `YYYY-MM-DD`; most ranges default to the seven days ending today.

| Tool | What it returns |
| --- | --- |
| `garmin_get_training_readiness` | Training readiness score and the factors behind it for a day |
| `garmin_get_training_status` | Training status, training load, and VO2 max as of a day |
| `garmin_get_vo2max` | Daily VO2 max estimates across a range |
| `garmin_get_race_predictions` | Predicted 5K to marathon times: latest, or daily or monthly across a range |
| `garmin_get_endurance_score` | Endurance score across a range, daily or weekly |
| `garmin_get_hill_score` | Daily hill score across a range |
| `garmin_get_running_tolerance` | Running tolerance across a range, daily or weekly |
| `garmin_get_lactate_threshold` | Latest lactate threshold heart rate and speed |
| `garmin_get_cycling_ftp` | Latest cycling FTP |
| `garmin_get_personal_records` | Personal records across sports |
| `garmin_get_respiration` | Respiration rate through a day |
| `garmin_get_stress_timeline` | Stress level through a day (`garmin_get_stress` has daily totals) |
| `garmin_get_floors` | Floors climbed and descended through a day |
| `garmin_get_blood_pressure` | Blood pressure measurements across a range |
| `garmin_get_active_training_plans` | Training plans active on a day |
| `garmin_get_training_plan` | One training plan's phases and workouts |
| `garmin_get_coach_workouts` | Garmin Coach and training plan workouts around a day, usually the current week |
| `garmin_get_scheduled_workouts` | Workouts on the calendar across a range |
| `garmin_get_calendar_month` | One month of the Garmin Connect calendar: workouts, plan days, races, and activities |
| `garmin_list_workouts` | Workouts in the workout library |
| `garmin_get_workout` | One workout's steps and targets |
| `garmin_get_devices` | Devices registered to the account |
| `garmin_get_gear` | Gear such as shoes and bikes |

| `garmin_get_activity_exercise_sets` | Recorded exercise sets for an activity ID |
| `garmin_get_activity_splits` | Recorded splits for an activity ID |
| `garmin_get_strength_benchmarks` | Available Garmin strength benchmarks |

### Garmin Personal API tools

These tools use an optional Personal API key. A Garmin Connect sign-in alone is sufficient for the Garmin Connect tools above.

| Tool | What it returns |
| --- | --- |
| `garmin_get_day` | One day at a glance: summary, sleep, HRV, Body Battery, stress, and activities |
| `garmin_get_daily_summary` | Every all-day wellness total for one date |
| `garmin_get_daily_summaries` | Daily summaries across a range |
| `garmin_get_steps` | Daily steps, distance, and goal |
| `garmin_get_stress` | Daily stress level and time in each stress band |
| `garmin_get_hydration` | Daily water intake, goal, and sweat loss |
| `garmin_get_body_battery` | Daily charge and drain with the events behind them; `chunks` for per-interval lows and highs |
| `garmin_get_heart_rate` | Resting, minimum, and maximum HR and abnormal HR alerts; all-day samples with `include_samples` |
| `garmin_get_spo2` | SpO2 averages, hourly averages, and altitude acclimation |
| `garmin_get_wellness_activities` | Wellness activities recorded by the device |
| `garmin_get_sleep` | One night of sleep: score, stages, and overnight vitals |
| `garmin_get_sleep_summaries` | Nightly sleep records across a range |
| `garmin_get_hrv` | One night of HRV with every reading |
| `garmin_get_hrv_summaries` | Nightly HRV summaries, baseline, and status across a range |
| `garmin_get_weight` | Daily weight and the range average; every weigh-in with `include_all` |
| `garmin_get_weight_goals` | Weight goals in effect during a range |
| `garmin_get_food_log` | Nutrition log: foods, nutrients, and goals |
| `garmin_search_activities` | Activity search by type, dates, distance, power, start area, dive filters, and more |
| `garmin_get_activity` | One activity in full, with splits |
| `garmin_get_activity_workouts` | The structured workout followed during an activity |
| `garmin_download_activity` | Save an activity's original file (a ZIP holding the .fit) locally; stdio only |
| `garmin_get_profile` | Profile settings: units, display formats, time zone |
| `garmin_get_heart_rate_zones` | Heart rate zones per sport |
| `garmin_get_fitness_age` | Fitness age and its components |
| `garmin_get_menstrual_cycle` | Menstrual cycle summary |
| `garmin_get_menstrual_day` | One day's logged entries and cycle detail |


## Configuration

| Setting | Purpose |
| --- | --- |
| `GARMIN_CONNECT_DOMAIN` | Garmin account region, `garmin.com` by default or `garmin.cn` |
| `GARMIN_MCP_HTTP_TOKEN_FILE` | Absolute path to the remote MCP bearer token file |
| `GARMIN_PERSONAL_API_KEY` | Optional Personal API key override |
| `GARMIN_PERSONAL_API_BASE_URL` | Optional Personal API region URL |
| `GARMIN_MCP_DOWNLOAD_DIR` | Absolute destination for stdio activity downloads |
| `GARMIN_MCP_READ_ONLY` | Set to true to disable workout mutations, including in Compose |
| `GARMIN_MCP_PORT` | Compose host port, default 8491 |
| `GARMIN_MCP_ALLOWED_HOST` | Compose hostname admitted by the MCP Host and Origin guard |
| `GARMIN_MCP_IMAGE` | Locally built or pulled Compose image to run |

Use [deployment](docs/DEPLOYMENT.md) for updates and rollbacks and [troubleshooting](docs/TROUBLESHOOTING.md) for authentication and operation errors. The unofficial API can change without notice. Treat the HTTP bearer token and persisted Garmin state as credentials.

## Development

```sh
go vet -mod=readonly ./...
go test -mod=readonly -race ./...
go build -mod=readonly ./cmd/garmin-mcp
docker compose config --quiet
docker build -t garmin-mcp:local .
```

Normal tests use mocked Garmin services and require no account. The GitHub Release workflow publishes only when manually run from this fork's `main`. [Release setup](docs/DEPLOYMENT.md#github-actions-and-releases)

## Upstream and license

This project builds on [re3turn/garmin-mcp](https://github.com/re3turn/garmin-mcp). It retains the upstream Go module path to keep imports compatible. Clone and build with the commands above so the source comes from this fork. See [reference revisions](CAPABILITIES.md#reference-revisions) and the [MIT license](LICENSE).
