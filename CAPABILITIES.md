# Garmin Connect capabilities

| Capability | API | Status |
| --- | --- | --- |
| Activity, wellness, and profile reads | Personal API | Existing and mock-tested |
| Readiness, training status, workout and calendar reads, device listing | Garmin Connect | Existing and mock-tested |
| Strength benchmarks, recorded sets, and activity splits | Garmin Connect | Implemented and mock-tested |
| Running and cycling workout drafts | Local Garmin DTO builder | Implemented and mock-tested |
| Native strength drafts with expanded sets and curated exercise search | Local Garmin DTO builder | Implemented and mock-tested |
| Native pool swim drafts in meters and yards | Local Garmin DTO builder | Implemented and mock-tested. Pool payloads, strokes, drills, and targets need live round trips |
| Workout creation and date scheduling | Garmin Connect | Approval-gated and mock-tested. Live acceptance pending |
| Mixed training plan preview | Local | Implemented. Bulk apply and versioning pending. Optional schedule check flags occupied dates and duplicate library IDs |
| Comprehensive catalog, history aggregation, open-water workouts, medley, send-off intervals | Garmin Connect | Pending |
| Workout updates, unscheduling, deletion, and device delivery | Garmin Connect | Pending |
| Health logging, activity edits, courses, race events, gear writes, and nutrition writes | Garmin Connect | Pending |
| Physical Epix Gen 2 synchronization and ChatGPT OAuth | Device and MCP | Unverified |

## Reference revisions

All five references carry MIT license files at the revisions below. The Go code independently implements reviewed wire formats. Exercise identifiers were cross-checked against the Go reference catalog. Redistribution terms for the full scraped catalog were unclear, so this fork uses a curated subset of identifiers.

| Reference | Revision | Evidence reviewed |
| --- | --- | --- |
| [goosegit97/garmin-mcp](https://github.com/goosegit97/garmin-mcp/tree/cc5d479aa31c20015587b8bb38abf5b6df51be8e) | `cc5d479aa31c20015587b8bb38abf5b6df51be8e` | Go workout DTOs, method and route tests, batch failure handling, confirmation flag |
| [cyberjunky/python-garminconnect](https://github.com/cyberjunky/python-garminconnect/tree/82bc11073b597d20f8b080b7aeaac8d4cef4fc3e) | `82bc11073b597d20f8b080b7aeaac8d4cef4fc3e` | Workout enums and repeat shape, update tests, reschedule and device delivery methods |
| [Taxuspt/garmin_mcp](https://github.com/Taxuspt/garmin_mcp/tree/a2ca5fcac34524b83814fe2fcf3d479f8a75983f) | `a2ca5fcac34524b83814fe2fcf3d479f8a75983f` | Workout builders and scheduling and unscheduling tests |
| [xcbbc21/garmin-connect-mcp](https://github.com/xcbbc21/garmin-connect-mcp/tree/bcfb1bfb8f53d791c91bbe43cd603bb6e042fdd8) | `bcfb1bfb8f53d791c91bbe43cd603bb6e042fdd8` | Streamable client adapter tests and calendar verification notes |
| [myke239/garmin-connect-mcp](https://github.com/myke239/garmin-connect-mcp/tree/822fe4c0eb60a949732dd8a13de5d5d6fd444412) | `822fe4c0eb60a949732dd8a13de5d5d6fd444412` | Workout-type discovery tests and runtime route allowlist |

The references distinguish the workout library ID used for scheduling from the schedule entry ID used for removal. Their automated tests establish request shapes. Live Garmin acceptance and device behavior require separate checks.

Primary upstream was inspected at [00be89703e742c73fa44f163a99d2ac06a41746a](https://github.com/re3turn/garmin-mcp/tree/00be89703e742c73fa44f163a99d2ac06a41746a).
