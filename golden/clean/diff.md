# marlin-config-diff: golden/clean/old -> golden/clean/new

## Summary

| File | Changed | Enabled | Disabled | Added | Removed | Moved |
|---|---|---|---|---|---|---|
| Configuration.h | 4 | 1 | 0 | 0 | 0 | 0 |
| Configuration_adv.h | 0 | 0 | 0 | 0 | 0 | 0 |

## Changes

| Status | Location | Name | Change |
|---|---|---|---|
| CHANGED | Configuration.h:10 | BAUDRATE | 250000 -> 115200 |
| ENABLED | Configuration.h:11 | CUSTOM_MACHINE_NAME | off "DEMO Printer" -> on "DEMO Printer" |
| CHANGED | Configuration.h:39 | DEFAULT_AXIS_STEPS_PER_UNIT | {80,80,400,500} -> {80,80,400,93} |
| CHANGED | Configuration.h:42 | X_BED_SIZE | 200 -> 220 |
| CHANGED | Configuration.h:43 | Y_BED_SIZE | 200 -> 220 |

## Risks (2)

| Severity | ID | Name | Message | Location |
|---|---|---|---|---|
| INFO | RISK014 | DEFAULT_AXIS_STEPS_PER_UNIT | DEFAULT_AXIS_STEPS_PER_UNIT changed: [3] 500 -> 93 | Configuration.h:39 |
| INFO | RISK015 | BAUDRATE | BAUDRATE changed: 250000 -> 115200 | Configuration.h:10 |
