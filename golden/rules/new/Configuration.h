/* Synthetic rule test input for the Go port. Written from zero. */
#define CONFIGURATION_H_VERSION 02010300
#define MOTHERBOARD BOARD_DEMO_TWO
#define SERIAL_PORT 0
#define TEMP_SENSOR_0 5
#define TEMP_SENSOR_1 1
#define TEMP_SENSOR_BED 0
#define TEMP_SENSOR_CHAMBER 3
//#define THERMAL_PROTECTION_HOTENDS
// #define THERMAL_PROTECTION_CHAMBER
#define HEATER_0_MINTEMP -1
#define HEATER_1_MAXTEMP 300.0
#define BED_MAXTEMP 150.0
#define CHAMBER_MAXTEMP (BED_MAXTEMP - 40)
#define HOTEND_OVERSHOOT 20
#define DEFAULT_MAX_FEEDRATE {300,300,5.0,30}
#define DEFAULT_MAX_ACCELERATION { 3000, 3000, 100, 500 }
#define DEMO_ONLY_NEW 1
#define DEMO_TURN_ON
#define DEMO_SAME_FLOAT 2.0
#define DEMO_UNDEF_ME 3
#undef DEMO_UNDEF_ME
#ifdef DEMO_PANEL
  #define DEMO_GUARDED 1
#elifdef DEMO_OTHER
  #define DEMO_GUARDED 5
#endif
//#define DEMO_OFF_VALUE 2
#define DEMO_CLAMP(v) ((v) < 1 ? 1 : (v))
#define DEMO_ARR \
  { 1, \
    2 }
#define DEMO_LABEL "café | demo"  // latin-1 byte
