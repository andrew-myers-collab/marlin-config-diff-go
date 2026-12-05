# marlin-config-diff: golden/defects/old -> golden/defects/new

## Risks (9)

| Severity | ID | Name | Message | Location |
|---|---|---|---|---|
| CRITICAL | RISK002 | THERMAL_PROTECTION_BED | THERMAL_PROTECTION_BED disabled while TEMP_SENSOR_BED = 1 | Configuration.h:30 |
| HIGH | RISK004 | PREVENT_COLD_EXTRUSION | PREVENT_COLD_EXTRUSION disabled | Configuration.h:32 |
| HIGH | RISK006 | HEATER_0_MAXTEMP | HEATER_0_MAXTEMP raised 275 -> 315 | Configuration.h:23 |
| HIGH | RISK010 | MAX_SOFTWARE_ENDSTOPS | MAX_SOFTWARE_ENDSTOPS disabled | Configuration.h:36 |
| WARNING | RISK005 | EXTRUDE_MINTEMP | EXTRUDE_MINTEMP lowered 170 -> 140 | Configuration.h:33 |
| WARNING | RISK007 | THERMAL_PROTECTION_PERIOD | THERMAL_PROTECTION_PERIOD raised 40 -> 120 | Configuration_adv.h:9 |
| WARNING | RISK008 | WATCH_TEMP_INCREASE | WATCH_TEMP_INCREASE lowered 2 -> 1 | Configuration_adv.h:12 |
| WARNING | VER001 | CONFIGURATION_ADV_H_VERSION | CONFIGURATION_ADV_H_VERSION differs: 02010300 (2.1.3.0) -> 02010208 (2.1.2.8) | Configuration_adv.h:5 |
| WARNING | VER002 | CONFIGURATION_ADV_H_VERSION | new side: CONFIGURATION_H_VERSION 02010300 differs from CONFIGURATION_ADV_H_VERSION 02010208 | Configuration_adv.h:5 |
