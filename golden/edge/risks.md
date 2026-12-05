# marlin-config-diff: golden/edge/old/Configuration.h -> golden/edge/new/Configuration.h

## Risks (3)

| Severity | ID | Name | Message | Location |
|---|---|---|---|---|
| WARNING | PARSE001 |  | [new] #if has no #endif: !(defined(DEMO_PANEL)) | Configuration.h:52 |
| WARNING | RISK011 | TEMP_SENSOR_0 | TEMP_SENSOR_0 changed 1 -> 5; re-check PID and protection values | Configuration.h:20 |
| INFO | PARSE002 |  | [new] duplicate define TEMP_SENSOR_0 (first at line 18); last one wins | Configuration.h:20 |
