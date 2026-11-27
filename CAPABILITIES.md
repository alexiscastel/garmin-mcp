# Garmin Connect capabilities

| Capability | API | Status |
| --- | --- | --- |
| Activity, wellness, and profile reads | Garmin Personal API | Existing |
| Workout library, individual workouts, scheduled workouts, and calendar reads | Unofficial Garmin Connect | Existing with `--unofficial` |
| Structured running and cycling workout previews | Local validation for the unofficial workout service | Implemented and tested without account access |
| Workout create, update, delete, schedule, unschedule, reschedule, and batch plans | Unofficial Garmin Connect | Reference implementations reviewed. Execution pending |
| Strength exercise identifiers, swim steps, and performance targets | Unofficial Garmin Connect | Payloads require further validation before exposure |
| Activity edits and health logging | Unofficial Garmin Connect | Unverified |
| Courses, device delivery, race events, gear writes, nutrition, training settings | Unofficial Garmin Connect | Unverified |
| Garmin Epix Gen 2 synchronization | Garmin Connect and device firmware | Unverified |

## Reference revisions

All five references carry MIT license files at the revisions below. The preview code uses independently written Go code based on the documented wire format. It incorporates no third-party source code.

| Reference | Revision | Evidence reviewed |
| --- | --- | --- |
| [goosegit97/garmin-mcp](https://github.com/goosegit97/garmin-mcp/tree/cc5d479aa31c20015587b8bb38abf5b6df51be8e) | `cc5d479aa31c20015587b8bb38abf5b6df51be8e` | Go workout DTOs, method and route tests, batch failure handling, confirmation flag |
| [cyberjunky/python-garminconnect](https://github.com/cyberjunky/python-garminconnect/tree/82bc11073b597d20f8b080b7aeaac8d4cef4fc3e) | `82bc11073b597d20f8b080b7aeaac8d4cef4fc3e` | Workout enums and repeat shape, update tests, reschedule and device delivery methods |
| [Taxuspt/garmin_mcp](https://github.com/Taxuspt/garmin_mcp/tree/a2ca5fcac34524b83814fe2fcf3d479f8a75983f) | `a2ca5fcac34524b83814fe2fcf3d479f8a75983f` | Workout builders and scheduling and unscheduling tests |
| [xcbbc21/garmin-connect-mcp](https://github.com/xcbbc21/garmin-connect-mcp/tree/bcfb1bfb8f53d791c91bbe43cd603bb6e042fdd8) | `bcfb1bfb8f53d791c91bbe43cd603bb6e042fdd8` | Streamable client adapter tests and calendar verification notes |
| [myke239/garmin-connect-mcp](https://github.com/myke239/garmin-connect-mcp/tree/822fe4c0eb60a949732dd8a13de5d5d6fd444412) | `822fe4c0eb60a949732dd8a13de5d5d6fd444412` | Workout-type discovery tests and runtime route allowlist |

The references distinguish the workout library ID used for scheduling from the schedule entry ID used for removal. Their automated tests establish request shapes. Live Garmin acceptance and device behavior require separate checks.
