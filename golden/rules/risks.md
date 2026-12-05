# marlin-config-diff: golden/rules/old -> golden/rules/new

## Risks (18)

| Severity | ID | Name | Message | Location |
|---|---|---|---|---|
| CRITICAL | RISK001 | THERMAL_PROTECTION_HOTENDS | THERMAL_PROTECTION_HOTENDS disabled | Configuration.h:9 |
| HIGH | RISK003 | THERMAL_PROTECTION_CHAMBER | THERMAL_PROTECTION_CHAMBER disabled while TEMP_SENSOR_CHAMBER = 3 | Configuration.h:10 |
| HIGH | RISK006 | HEATER_1_MAXTEMP | HEATER_1_MAXTEMP raised 0x113 -> 300.0 | Configuration.h:12 |
| HIGH | RISK009 | HEATER_0_MINTEMP | HEATER_0_MINTEMP lowered 5 -> -1 | Configuration.h:11 |
| HIGH | RISK009 | BED_MINTEMP | BED_MINTEMP lowered 5 -> 0 | Configuration_adv.h:4 |
| WARNING | RISK008 | WATCH_BED_TEMP_INCREASE | WATCH_BED_TEMP_INCREASE lowered 2 -> 1 | Configuration_adv.h:3 |
| WARNING | RISK011 | TEMP_SENSOR_0 | TEMP_SENSOR_0 changed 1 -> 5; re-check PID and protection values | Configuration.h:5 |
| WARNING | RISK011 | TEMP_SENSOR_BED | TEMP_SENSOR_BED changed 1 -> 0; re-check PID and protection values | Configuration.h:7 |
| WARNING | RISK012 | HOTEND_OVERSHOOT | HOTEND_OVERSHOOT raised 15 -> 20 | Configuration.h:15 |
| WARNING | RISK013 | PREVENT_LENGTHY_EXTRUDE | PREVENT_LENGTHY_EXTRUDE disabled | Configuration.h:16 |
| WARNING | VER001 | CONFIGURATION_ADV_H_VERSION | CONFIGURATION_ADV_H_VERSION differs: 02010300 (2.1.3.0) -> 02010208 (2.1.2.8) | Configuration_adv.h:1 |
| WARNING | VER002 | CONFIGURATION_ADV_H_VERSION | new side: CONFIGURATION_H_VERSION 02010300 differs from CONFIGURATION_ADV_H_VERSION 02010208 | Configuration_adv.h:1 |
| INFO | PARSE002 |  | [new] duplicate define DEMO_RATE (first at line 6); last one wins | Configuration_adv.h:7 |
| INFO | RISK014 | DEFAULT_MAX_FEEDRATE | DEFAULT_MAX_FEEDRATE changed: [3] 25 -> 30 | Configuration.h:16 |
| INFO | RISK014 | DEFAULT_MAX_ACCELERATION | DEFAULT_MAX_ACCELERATION changed: [3] (none) -> 500 | Configuration.h:17 |
| INFO | RISK015 | MOTHERBOARD | MOTHERBOARD changed: BOARD_DEMO_ONE -> BOARD_DEMO_TWO | Configuration.h:3 |
| INFO | RISK015 | BAUDRATE | BAUDRATE changed: 250000 -> 115200 | Configuration_adv.h:5 |
| INFO | RISK099 | CHAMBER_MAXTEMP | RISK006 not checked for CHAMBER_MAXTEMP: value is an expression ((BED_MAXTEMP - 50) -> (BED_MAXTEMP - 40)) | Configuration.h:14 |
