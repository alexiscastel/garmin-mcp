# Authentication

## Garmin Connect

Run `garmin-mcp auth` in a terminal. Type your Garmin email and password and provide any MFA code Garmin requests. The password is used for the sign-in and is never written to disk. `auth --unofficial` still selects the same workflow.

```sh
garmin-mcp auth --check
garmin-mcp doctor
```

On Docker, run `docker compose run --rm garmin-mcp auth` from an interactive terminal. The named volume contains encrypted authentication files and the Linux encryption key, so protect the volume and its backups. The server refreshes the tokens when Garmin accepts refresh requests. Sign in again if Garmin rejects refresh. Restart the service when switching accounts so cached account state is cleared.

## Optional Garmin Personal API

Create a personal API key in Garmin Connect, then run `garmin-mcp auth --official` and `garmin-mcp auth --official --check`. In Docker use `docker compose run --rm garmin-mcp auth --official`. The official and unofficial clients maintain their own tokens.

## MCP connection

A local stdio client launches Garmin MCP as the current OS user. For HTTP, set `GARMIN_MCP_HTTP_TOKEN_FILE`, use HTTPS at the external boundary, and send `Authorization: Bearer <token>` on every MCP request. A single deployment token grants access to this deployment's Garmin account and must be kept private.

Workout writes require form elicitation. The client must show the requested confirmation to a human and return their answer. Use `serve --read-only` where the client is read-only or the deployment should prevent all workout mutations. See [remote MCP and ChatGPT](DEPLOYMENT.md#remote-mcp-and-chatgpt) for OAuth gateway requirements.
