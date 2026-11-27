# Architecture

The Personal API client obtains a token using an optional API key. The separate Garmin Connect client uses account sign-in, MFA where offered, and sealed tokens. The server registers both clients' tools by default. Local previews use no credentials or network.

The workout builders map typed drafts to a shared Garmin workout envelope. Running and cycling use bounded repeat groups. Strength expands each set with its own load, end condition, and notes. Pool swimming expands repetitions and inserts fixed rests. The pool preserves the supplied unit, while wire distance is in meters. Target and sport fields are based on the reference implementations.

The staging tools bind an exact payload to an account and MCP session. They issue a five-minute confirmation. The execution tool requests client form elicitation. Older MCP versions send a server-to-client request. Multi-round-trip calls echo a second server-generated approval state. The MCP client must present the request to a human and convey the decision.

A workout write resolves the Garmin account with the same token used for the POST. The journal key includes the account and validated operation. An exclusive synced record claims the attempt before dispatch. Records include the operation type, timestamps, Garmin IDs, and status. They omit credentials and raw workout details. The process rate-limits approved writes, stops at redirects, and sends a mutation at most once per journaled operation.

A later attempt can reconcile ambiguous outcomes. Creation looks for a deterministic marker appended to the workout's description. Scheduling checks dated records for the library ID and reports a separate schedule entry ID. Unreconciled operations stay held.

Non-loopback HTTP requires bearer authentication. Remote write handlers check the authenticated request context. Stdio runs under the invoking OS user. `--read-only` removes mutation tools. ChatGPT OAuth connections require a separately configured gateway.
