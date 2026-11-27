# Architecture

The Personal API client uses an API key and its own token flow. The unofficial Garmin Connect client uses the regional Garmin account sign-in, supports MFA, and refreshes its separately stored session tokens. The CLI registers the unofficial tools only with `--unofficial`. Stdio and Streamable HTTP use the same MCP tool registration, with local file download available over stdio.

`garmin_preview_workout` shares that opt-in and runs entirely inside the server. Its bounded MCP schema permits executable steps and one level of repeats. The Go validator canonicalizes time to seconds and distance to meters, then emits the unofficial workout service DTO. The preview does not load credentials or call Garmin. Unit and MCP transport tests exercise conversion, validation, and delivery to a calling client.

## Proposed write path

Before enabling workout mutations, persist an account-scoped operation record and bind a short-lived, single-use confirmation ID to the canonical payload. Use a trusted client approval interaction before atomically claiming that record. An ambiguous response must leave a durable record and trigger reconciliation through Garmin reads before another send. Audit state transitions without collecting tokens or raw workout content. Account identity and outbound mutations must use the same authenticated Garmin session.

Require explicit per-category write grants before exposing mutation tools. Existing Streamable HTTP runs without built-in authentication. Remote write support requires validated MCP caller authentication and an approval flow supported by the target client. Keep the mutation path separate from the Personal API client and preserve the read-only defaults.
