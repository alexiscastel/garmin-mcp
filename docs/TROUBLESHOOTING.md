# Troubleshooting

| Symptom | Check |
| --- | --- |
| Liveness succeeds but Garmin tools fail | Run `garmin-mcp doctor` or `docker compose run --rm garmin-mcp doctor`. |
| Garmin sign-in rejected or expired | Verify `GARMIN_CONNECT_DOMAIN`, then run `auth` interactively. Garmin may reject or throttle unofficial sign-ins. |
| MCP returns HTTP 401 | Check that the proxy preserves the bearer header or the gateway injects the private deployment token after OAuth validation. |
| MCP returns HTTP 403 for the Host or Origin | Set the external hostname in `GARMIN_MCP_ALLOWED_HOST` or `--allowed-host` and recreate the service. |
| Token file permission denied | Confirm the mount exists and UID 10001 can read it. Keep its parent directory private on the host. |
| Write tools are missing | Check `--read-only`, `--no-unofficial`, and whether HTTP authentication is configured. |
| Approval is unsupported or expired | Use a client with human-facing form elicitation and stage a fresh preview. |
| Operation outcome is unknown | Stage the same exact operation. Execution checks the journal and re-reads Garmin. Unreconciled attempts stay held. Check the workout library and calendar before taking manual action. |
| Workout is absent on the watch | Retrieve its library record, check the schedule, then sync and inspect the physical watch. |
| Tool requires a Personal API key | Run `auth --official` or use an equivalent Garmin Connect tool listed in the README. |

Inspect startup logs with `docker compose logs --tail=100 garmin-mcp`.
