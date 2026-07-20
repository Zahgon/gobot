//nolint:dupl,gocritic,lll // seems to be useful here
package mavlink

var messages = map[uint8]MAVLinkMessage{
	0:   &Heartbeat{},
	1:   &SysStatus{},
	2:   &SystemTime{},
	4:   &Ping{},
	5:   &ChangeOperatorControl{},
	6:   &ChangeOperatorControlAck{},
	7:   &AuthKey{},
	11:  &SetMode{},
	20:  &ParamRequestRead{},
	21:  &ParamRequestList{},
	22:  &ParamValue{},
	23:  &ParamSet{},
	24:  &GpsRawInt{},
	25:  &GpsStatus{},
	26:  &ScaledImu{},
	27:  &RawImu{},
	28:  &RawPressure{},
	29:  &ScaledPressure{},
	30:  &Attitude{},
	31:  &AttitudeQuaternion{},
	32:  &LocalPositionNed{},
	33:  &GlobalPositionInt{},
	34:  &RcChannelsScaled{},
	35:  &RcChannelsRaw{},
	36:  &ServoOutputRaw{},
	37:  &MissionRequestPartialList{},
	38:  &MissionWritePartialList{},
	39:  &MissionItem{},
	40:  &MissionRequest{},
	41:  &MissionSetCurrent{},
	42:  &MissionCurrent{},
	43:  &MissionRequestList{},
	44:  &MissionCount{},
	45:  &MissionClearAll{},
	46:  &MissionItemReached{},
	47:  &MissionAck{},
	48:  &SetGpsGlobalOrigin{},
	49:  &GpsGlobalOrigin{},
	50:  &SetLocalPositionSetpoint{},
	51:  &LocalPositionSetpoint{},
	52:  &GlobalPositionSetpointInt{},
	53:  &SetGlobalPositionSetpointInt{},
	54:  &SafetySetAllowedArea{},
	55:  &SafetyAllowedArea{},
	56:  &SetRollPitchYawThrust{},
	57:  &SetRollPitchYawSpeedThrust{},
	58:  &RollPitchYawThrustSetpoint{},
	59:  &RollPitchYawSpeedThrustSetpoint{},
	60:  &SetQuadMotorsSetpoint{},
	61:  &SetQuadSwarmRollPitchYawThrust{},
	62:  &NavControllerOutput{},
	63:  &SetQuadSwarmLedRollPitchYawThrust{},
	64:  &StateCorrection{},
	65:  &RcChannels{},
	66:  &RequestDataStream{},
	67:  &DataStream{},
	69:  &ManualControl{},
	70:  &RcChannelsOverride{},
	74:  &VfrHud{},
	76:  &CommandLong{},
	77:  &CommandAck{},
	80:  &RollPitchYawRatesThrustSetpoint{},
	81:  &ManualSetpoint{},
	82:  &AttitudeSetpointExternal{},
	83:  &LocalNedPositionSetpointExternal{},
	84:  &GlobalPositionSetpointExternalInt{},
	89:  &LocalPositionNedSystemGlobalOffset{},
	90:  &HilState{},
	91:  &HilControls{},
	92:  &HilRcInputsRaw{},
	100: &OpticalFlow{},
	101: &GlobalVisionPositionEstimate{},
	102: &VisionPositionEstimate{},
	103: &VisionSpeedEstimate{},
	104: &ViconPositionEstimate{},
	105: &HighresImu{},
	106: &OmnidirectionalFlow{},
	107: &HilSensor{},
	108: &SimState{},
	109: &RadioStatus{},
	110: &FileTransferStart{},
	111: &FileTransferDirList{},
	112: &FileTransferRes{},
	113: &HilGps{},
	114: &HilOpticalFlow{},
	115: &HilStateQuaternion{},
	116: &ScaledImu2{},
	117: &LogRequestList{},
	118: &LogEntry{},
	119: &LogRequestData{},
	120: &LogData{},
	121: &LogErase{},
	122: &LogRequestEnd{},
	123: &GpsInjectData{},
	124: &Gps2Raw{},
	125: &PowerStatus{},
	126: &SerialControl{},
	127: &GpsRtk{},
	128: &Gps2Rtk{},
	130: &DataTransmissionHandshake{},
	131: &EncapsulatedData{},
	132: &DistanceSensor{},
	133: &TerrainRequest{},
	134: &TerrainData{},
	135: &TerrainCheck{},
	136: &TerrainReport{},
	147: &BatteryStatus{},
	148: &Setpoint8Dof{},
	149: &Setpoint6Dof{},
	249: &MemoryVect{},
	250: &DebugVect{},
	251: &NamedValueFloat{},
	252: &NamedValueInt{},
	253: &Statustext{},
	254: &Debug{},
}

func NewMAVLinkMessage(msgid uint8, data []byte) (MAVLinkMessage, error) {
	_ = "STUB: not implemented"
	return *new(MAVLinkMessage), nil
}

const (
	MAV_AUTOPILOT_GENERIC                                      = 0
	MAV_AUTOPILOT_PIXHAWK                                      = 1
	MAV_AUTOPILOT_SLUGS                                        = 2
	MAV_AUTOPILOT_ARDUPILOTMEGA                                = 3
	MAV_AUTOPILOT_OPENPILOT                                    = 4
	MAV_AUTOPILOT_GENERIC_WAYPOINTS_ONLY                       = 5
	MAV_AUTOPILOT_GENERIC_WAYPOINTS_AND_SIMPLE_NAVIGATION_ONLY = 6
	MAV_AUTOPILOT_GENERIC_MISSION_FULL                         = 7
	MAV_AUTOPILOT_INVALID                                      = 8
	MAV_AUTOPILOT_PPZ                                          = 9
	MAV_AUTOPILOT_UDB                                          = 10
	MAV_AUTOPILOT_FP                                           = 11
	MAV_AUTOPILOT_PX4                                          = 12
	MAV_AUTOPILOT_SMACCMPILOT                                  = 13
	MAV_AUTOPILOT_AUTOQUAD                                     = 14
	MAV_AUTOPILOT_ARMAZILA                                     = 15
	MAV_AUTOPILOT_AEROB                                        = 16
	MAV_AUTOPILOT_ENUM_END                                     = 17
)

const (
	MAV_TYPE_GENERIC            = 0
	MAV_TYPE_FIXED_WING         = 1
	MAV_TYPE_QUADROTOR          = 2
	MAV_TYPE_COAXIAL            = 3
	MAV_TYPE_HELICOPTER         = 4
	MAV_TYPE_ANTENNA_TRACKER    = 5
	MAV_TYPE_GCS                = 6
	MAV_TYPE_AIRSHIP            = 7
	MAV_TYPE_FREE_BALLOON       = 8
	MAV_TYPE_ROCKET             = 9
	MAV_TYPE_GROUND_ROVER       = 10
	MAV_TYPE_SURFACE_BOAT       = 11
	MAV_TYPE_SUBMARINE          = 12
	MAV_TYPE_HEXAROTOR          = 13
	MAV_TYPE_OCTOROTOR          = 14
	MAV_TYPE_TRICOPTER          = 15
	MAV_TYPE_FLAPPING_WING      = 16
	MAV_TYPE_KITE               = 17
	MAV_TYPE_ONBOARD_CONTROLLER = 18
	MAV_TYPE_ENUM_END           = 19
)

const (
	MAV_MODE_FLAG_CUSTOM_MODE_ENABLED  = 1
	MAV_MODE_FLAG_TEST_ENABLED         = 2
	MAV_MODE_FLAG_AUTO_ENABLED         = 4
	MAV_MODE_FLAG_GUIDED_ENABLED       = 8
	MAV_MODE_FLAG_STABILIZE_ENABLED    = 16
	MAV_MODE_FLAG_HIL_ENABLED          = 32
	MAV_MODE_FLAG_MANUAL_INPUT_ENABLED = 64
	MAV_MODE_FLAG_SAFETY_ARMED         = 128
	MAV_MODE_FLAG_ENUM_END             = 129
)

const (
	MAV_MODE_FLAG_DECODE_POSITION_CUSTOM_MODE = 1
	MAV_MODE_FLAG_DECODE_POSITION_TEST        = 2
	MAV_MODE_FLAG_DECODE_POSITION_AUTO        = 4
	MAV_MODE_FLAG_DECODE_POSITION_GUIDED      = 8
	MAV_MODE_FLAG_DECODE_POSITION_STABILIZE   = 16
	MAV_MODE_FLAG_DECODE_POSITION_HIL         = 32
	MAV_MODE_FLAG_DECODE_POSITION_MANUAL      = 64
	MAV_MODE_FLAG_DECODE_POSITION_SAFETY      = 128
	MAV_MODE_FLAG_DECODE_POSITION_ENUM_END    = 129
)

const (
	MAV_GOTO_DO_HOLD                    = 0
	MAV_GOTO_DO_CONTINUE                = 1
	MAV_GOTO_HOLD_AT_CURRENT_POSITION   = 2
	MAV_GOTO_HOLD_AT_SPECIFIED_POSITION = 3
	MAV_GOTO_ENUM_END                   = 4
)

const (
	MAV_MODE_PREFLIGHT          = 0
	MAV_MODE_MANUAL_DISARMED    = 64
	MAV_MODE_TEST_DISARMED      = 66
	MAV_MODE_STABILIZE_DISARMED = 80
	MAV_MODE_GUIDED_DISARMED    = 88
	MAV_MODE_AUTO_DISARMED      = 92
	MAV_MODE_MANUAL_ARMED       = 192
	MAV_MODE_TEST_ARMED         = 194
	MAV_MODE_STABILIZE_ARMED    = 208
	MAV_MODE_GUIDED_ARMED       = 216
	MAV_MODE_AUTO_ARMED         = 220
	MAV_MODE_ENUM_END           = 221
)

const (
	MAV_STATE_UNINIT      = 0
	MAV_STATE_BOOT        = 1
	MAV_STATE_CALIBRATING = 2
	MAV_STATE_STANDBY     = 3
	MAV_STATE_ACTIVE      = 4
	MAV_STATE_CRITICAL    = 5
	MAV_STATE_EMERGENCY   = 6
	MAV_STATE_POWEROFF    = 7
	MAV_STATE_ENUM_END    = 8
)

const (
	MAV_COMP_ID_ALL            = 0
	MAV_COMP_ID_CAMERA         = 100
	MAV_COMP_ID_SERVO1         = 140
	MAV_COMP_ID_SERVO2         = 141
	MAV_COMP_ID_SERVO3         = 142
	MAV_COMP_ID_SERVO4         = 143
	MAV_COMP_ID_SERVO5         = 144
	MAV_COMP_ID_SERVO6         = 145
	MAV_COMP_ID_SERVO7         = 146
	MAV_COMP_ID_SERVO8         = 147
	MAV_COMP_ID_SERVO9         = 148
	MAV_COMP_ID_SERVO10        = 149
	MAV_COMP_ID_SERVO11        = 150
	MAV_COMP_ID_SERVO12        = 151
	MAV_COMP_ID_SERVO13        = 152
	MAV_COMP_ID_SERVO14        = 153
	MAV_COMP_ID_MAPPER         = 180
	MAV_COMP_ID_MISSIONPLANNER = 190
	MAV_COMP_ID_PATHPLANNER    = 195
	MAV_COMP_ID_IMU            = 200
	MAV_COMP_ID_IMU_2          = 201
	MAV_COMP_ID_IMU_3          = 202
	MAV_COMP_ID_GPS            = 220
	MAV_COMP_ID_UDP_BRIDGE     = 240
	MAV_COMP_ID_UART_BRIDGE    = 241
	MAV_COMP_ID_SYSTEM_CONTROL = 250
	MAV_COMPONENT_ENUM_END     = 251
)

const (
	MAV_SYS_STATUS_SENSOR_3D_GYRO                = 1
	MAV_SYS_STATUS_SENSOR_3D_ACCEL               = 2
	MAV_SYS_STATUS_SENSOR_3D_MAG                 = 4
	MAV_SYS_STATUS_SENSOR_ABSOLUTE_PRESSURE      = 8
	MAV_SYS_STATUS_SENSOR_DIFFERENTIAL_PRESSURE  = 16
	MAV_SYS_STATUS_SENSOR_GPS                    = 32
	MAV_SYS_STATUS_SENSOR_OPTICAL_FLOW           = 64
	MAV_SYS_STATUS_SENSOR_VISION_POSITION        = 128
	MAV_SYS_STATUS_SENSOR_LASER_POSITION         = 256
	MAV_SYS_STATUS_SENSOR_EXTERNAL_GROUND_TRUTH  = 512
	MAV_SYS_STATUS_SENSOR_ANGULAR_RATE_CONTROL   = 1024
	MAV_SYS_STATUS_SENSOR_ATTITUDE_STABILIZATION = 2048
	MAV_SYS_STATUS_SENSOR_YAW_POSITION           = 4096
	MAV_SYS_STATUS_SENSOR_Z_ALTITUDE_CONTROL     = 8192
	MAV_SYS_STATUS_SENSOR_XY_POSITION_CONTROL    = 16384
	MAV_SYS_STATUS_SENSOR_MOTOR_OUTPUTS          = 32768
	MAV_SYS_STATUS_SENSOR_RC_RECEIVER            = 65536
	MAV_SYS_STATUS_SENSOR_3D_GYRO2               = 131072
	MAV_SYS_STATUS_SENSOR_3D_ACCEL2              = 262144
	MAV_SYS_STATUS_SENSOR_3D_MAG2                = 524288
	MAV_SYS_STATUS_GEOFENCE                      = 1048576
	MAV_SYS_STATUS_AHRS                          = 2097152
	MAV_SYS_STATUS_TERRAIN                       = 4194304
	MAV_SYS_STATUS_SENSOR_ENUM_END               = 4194305
)

const (
	MAV_FRAME_GLOBAL                  = 0
	MAV_FRAME_LOCAL_NED               = 1
	MAV_FRAME_MISSION                 = 2
	MAV_FRAME_GLOBAL_RELATIVE_ALT     = 3
	MAV_FRAME_LOCAL_ENU               = 4
	MAV_FRAME_GLOBAL_INT              = 5
	MAV_FRAME_GLOBAL_RELATIVE_ALT_INT = 6
	MAV_FRAME_LOCAL_OFFSET_NED        = 7
	MAV_FRAME_BODY_NED                = 8
	MAV_FRAME_BODY_OFFSET_NED         = 9
	MAV_FRAME_GLOBAL_TERRAIN_ALT      = 10
	MAV_FRAME_ENUM_END                = 11
)

const (
	MAVLINK_DATA_STREAM_IMG_JPEG      = 1
	MAVLINK_DATA_STREAM_IMG_BMP       = 2
	MAVLINK_DATA_STREAM_IMG_RAW8U     = 3
	MAVLINK_DATA_STREAM_IMG_RAW32U    = 4
	MAVLINK_DATA_STREAM_IMG_PGM       = 5
	MAVLINK_DATA_STREAM_IMG_PNG       = 6
	MAVLINK_DATA_STREAM_TYPE_ENUM_END = 7
)

const (
	FENCE_ACTION_NONE            = 0
	FENCE_ACTION_GUIDED          = 1
	FENCE_ACTION_REPORT          = 2
	FENCE_ACTION_GUIDED_THR_PASS = 3
	FENCE_ACTION_ENUM_END        = 4
)

const (
	FENCE_BREACH_NONE     = 0
	FENCE_BREACH_MINALT   = 1
	FENCE_BREACH_MAXALT   = 2
	FENCE_BREACH_BOUNDARY = 3
	FENCE_BREACH_ENUM_END = 4
)

const (
	MAV_MOUNT_MODE_RETRACT           = 0
	MAV_MOUNT_MODE_NEUTRAL           = 1
	MAV_MOUNT_MODE_MAVLINK_TARGETING = 2
	MAV_MOUNT_MODE_RC_TARGETING      = 3
	MAV_MOUNT_MODE_GPS_POINT         = 4
	MAV_MOUNT_MODE_ENUM_END          = 5
)

const (
	MAV_CMD_NAV_WAYPOINT                 = 16
	MAV_CMD_NAV_LOITER_UNLIM             = 17
	MAV_CMD_NAV_LOITER_TURNS             = 18
	MAV_CMD_NAV_LOITER_TIME              = 19
	MAV_CMD_NAV_RETURN_TO_LAUNCH         = 20
	MAV_CMD_NAV_LAND                     = 21
	MAV_CMD_NAV_TAKEOFF                  = 22
	MAV_CMD_NAV_ROI                      = 80
	MAV_CMD_NAV_PATHPLANNING             = 81
	MAV_CMD_NAV_SPLINE_WAYPOINT          = 82
	MAV_CMD_NAV_GUIDED_ENABLE            = 92
	MAV_CMD_NAV_LAST                     = 95
	MAV_CMD_CONDITION_DELAY              = 112
	MAV_CMD_CONDITION_CHANGE_ALT         = 113
	MAV_CMD_CONDITION_DISTANCE           = 114
	MAV_CMD_CONDITION_YAW                = 115
	MAV_CMD_CONDITION_LAST               = 159
	MAV_CMD_DO_SET_MODE                  = 176
	MAV_CMD_DO_JUMP                      = 177
	MAV_CMD_DO_CHANGE_SPEED              = 178
	MAV_CMD_DO_SET_HOME                  = 179
	MAV_CMD_DO_SET_PARAMETER             = 180
	MAV_CMD_DO_SET_RELAY                 = 181
	MAV_CMD_DO_REPEAT_RELAY              = 182
	MAV_CMD_DO_SET_SERVO                 = 183
	MAV_CMD_DO_REPEAT_SERVO              = 184
	MAV_CMD_DO_FLIGHTTERMINATION         = 185
	MAV_CMD_DO_RALLY_LAND                = 190
	MAV_CMD_DO_GO_AROUND                 = 191
	MAV_CMD_DO_CONTROL_VIDEO             = 200
	MAV_CMD_DO_SET_ROI                   = 201
	MAV_CMD_DO_DIGICAM_CONFIGURE         = 202
	MAV_CMD_DO_DIGICAM_CONTROL           = 203
	MAV_CMD_DO_MOUNT_CONFIGURE           = 204
	MAV_CMD_DO_MOUNT_CONTROL             = 205
	MAV_CMD_DO_SET_CAM_TRIGG_DIST        = 206
	MAV_CMD_DO_FENCE_ENABLE              = 207
	MAV_CMD_DO_PARACHUTE                 = 208
	MAV_CMD_DO_INVERTED_FLIGHT           = 210
	MAV_CMD_DO_MOUNT_CONTROL_QUAT        = 220
	MAV_CMD_DO_GUIDED_CONTROLLER         = 221
	MAV_CMD_DO_GUIDED_LIMITS             = 222
	MAV_CMD_DO_LAST                      = 240
	MAV_CMD_PREFLIGHT_CALIBRATION        = 241
	MAV_CMD_PREFLIGHT_SET_SENSOR_OFFSETS = 242
	MAV_CMD_PREFLIGHT_STORAGE            = 245
	MAV_CMD_PREFLIGHT_REBOOT_SHUTDOWN    = 246
	MAV_CMD_OVERRIDE_GOTO                = 252
	MAV_CMD_MISSION_START                = 300
	MAV_CMD_COMPONENT_ARM_DISARM         = 400
	MAV_CMD_START_RX_PAIR                = 500
	MAV_CMD_ENUM_END                     = 501
)

const (
	MAV_DATA_STREAM_ALL             = 0
	MAV_DATA_STREAM_RAW_SENSORS     = 1
	MAV_DATA_STREAM_EXTENDED_STATUS = 2
	MAV_DATA_STREAM_RC_CHANNELS     = 3
	MAV_DATA_STREAM_RAW_CONTROLLER  = 4
	MAV_DATA_STREAM_POSITION        = 6
	MAV_DATA_STREAM_EXTRA1          = 10
	MAV_DATA_STREAM_EXTRA2          = 11
	MAV_DATA_STREAM_EXTRA3          = 12
	MAV_DATA_STREAM_ENUM_END        = 13
)

const (
	MAV_ROI_NONE     = 0
	MAV_ROI_WPNEXT   = 1
	MAV_ROI_WPINDEX  = 2
	MAV_ROI_LOCATION = 3
	MAV_ROI_TARGET   = 4
	MAV_ROI_ENUM_END = 5
)

const (
	MAV_CMD_ACK_OK                                 = 1
	MAV_CMD_ACK_ERR_FAIL                           = 2
	MAV_CMD_ACK_ERR_ACCESS_DENIED                  = 3
	MAV_CMD_ACK_ERR_NOT_SUPPORTED                  = 4
	MAV_CMD_ACK_ERR_COORDINATE_FRAME_NOT_SUPPORTED = 5
	MAV_CMD_ACK_ERR_COORDINATES_OUT_OF_RANGE       = 6
	MAV_CMD_ACK_ERR_X_LAT_OUT_OF_RANGE             = 7
	MAV_CMD_ACK_ERR_Y_LON_OUT_OF_RANGE             = 8
	MAV_CMD_ACK_ERR_Z_ALT_OUT_OF_RANGE             = 9
	MAV_CMD_ACK_ENUM_END                           = 10
)

const (
	MAV_PARAM_TYPE_UINT8    = 1
	MAV_PARAM_TYPE_INT8     = 2
	MAV_PARAM_TYPE_UINT16   = 3
	MAV_PARAM_TYPE_INT16    = 4
	MAV_PARAM_TYPE_UINT32   = 5
	MAV_PARAM_TYPE_INT32    = 6
	MAV_PARAM_TYPE_UINT64   = 7
	MAV_PARAM_TYPE_INT64    = 8
	MAV_PARAM_TYPE_REAL32   = 9
	MAV_PARAM_TYPE_REAL64   = 10
	MAV_PARAM_TYPE_ENUM_END = 11
)

const (
	MAV_RESULT_ACCEPTED             = 0
	MAV_RESULT_TEMPORARILY_REJECTED = 1
	MAV_RESULT_DENIED               = 2
	MAV_RESULT_UNSUPPORTED          = 3
	MAV_RESULT_FAILED               = 4
	MAV_RESULT_ENUM_END             = 5
)

const (
	MAV_MISSION_ACCEPTED          = 0
	MAV_MISSION_ERROR             = 1
	MAV_MISSION_UNSUPPORTED_FRAME = 2
	MAV_MISSION_UNSUPPORTED       = 3
	MAV_MISSION_NO_SPACE          = 4
	MAV_MISSION_INVALID           = 5
	MAV_MISSION_INVALID_PARAM1    = 6
	MAV_MISSION_INVALID_PARAM2    = 7
	MAV_MISSION_INVALID_PARAM3    = 8
	MAV_MISSION_INVALID_PARAM4    = 9
	MAV_MISSION_INVALID_PARAM5_X  = 10
	MAV_MISSION_INVALID_PARAM6_Y  = 11
	MAV_MISSION_INVALID_PARAM7    = 12
	MAV_MISSION_INVALID_SEQUENCE  = 13
	MAV_MISSION_DENIED            = 14
	MAV_MISSION_RESULT_ENUM_END   = 15
)

const (
	MAV_SEVERITY_EMERGENCY = 0
	MAV_SEVERITY_ALERT     = 1
	MAV_SEVERITY_CRITICAL  = 2
	MAV_SEVERITY_ERROR     = 3
	MAV_SEVERITY_WARNING   = 4
	MAV_SEVERITY_NOTICE    = 5
	MAV_SEVERITY_INFO      = 6
	MAV_SEVERITY_DEBUG     = 7
	MAV_SEVERITY_ENUM_END  = 8
)

const (
	MAV_POWER_STATUS_BRICK_VALID                = 1
	MAV_POWER_STATUS_SERVO_VALID                = 2
	MAV_POWER_STATUS_USB_CONNECTED              = 4
	MAV_POWER_STATUS_PERIPH_OVERCURRENT         = 8
	MAV_POWER_STATUS_PERIPH_HIPOWER_OVERCURRENT = 16
	MAV_POWER_STATUS_CHANGED                    = 32
	MAV_POWER_STATUS_ENUM_END                   = 33
)

const (
	SERIAL_CONTROL_DEV_TELEM1   = 0
	SERIAL_CONTROL_DEV_TELEM2   = 1
	SERIAL_CONTROL_DEV_GPS1     = 2
	SERIAL_CONTROL_DEV_GPS2     = 3
	SERIAL_CONTROL_DEV_ENUM_END = 4
)

const (
	SERIAL_CONTROL_FLAG_REPLY     = 1
	SERIAL_CONTROL_FLAG_RESPOND   = 2
	SERIAL_CONTROL_FLAG_EXCLUSIVE = 4
	SERIAL_CONTROL_FLAG_BLOCKING  = 8
	SERIAL_CONTROL_FLAG_MULTI     = 16
	SERIAL_CONTROL_FLAG_ENUM_END  = 17
)

const (
	MAV_DISTANCE_SENSOR_LASER      = 0
	MAV_DISTANCE_SENSOR_ULTRASOUND = 1
	MAV_DISTANCE_SENSOR_ENUM_END   = 2
)

type Heartbeat struct {
	CUSTOM_MODE     uint32
	TYPE            uint8
	AUTOPILOT       uint8
	BASE_MODE       uint8
	SYSTEM_STATUS   uint8
	MAVLINK_VERSION uint8
}

func NewHeartbeat(CUSTOM_MODE uint32, TYPE uint8, AUTOPILOT uint8, BASE_MODE uint8, SYSTEM_STATUS uint8, MAVLINK_VERSION uint8) *Heartbeat {
	_ = "STUB: not implemented"
	return nil
}

func (*Heartbeat) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*Heartbeat) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*Heartbeat) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *Heartbeat) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *Heartbeat) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type SysStatus struct {
	ONBOARD_CONTROL_SENSORS_PRESENT uint32
	ONBOARD_CONTROL_SENSORS_ENABLED uint32
	ONBOARD_CONTROL_SENSORS_HEALTH  uint32
	LOAD                            uint16
	VOLTAGE_BATTERY                 uint16
	CURRENT_BATTERY                 int16
	DROP_RATE_COMM                  uint16
	ERRORS_COMM                     uint16
	ERRORS_COUNT1                   uint16
	ERRORS_COUNT2                   uint16
	ERRORS_COUNT3                   uint16
	ERRORS_COUNT4                   uint16
	BATTERY_REMAINING               int8
}

func NewSysStatus(ONBOARD_CONTROL_SENSORS_PRESENT uint32, ONBOARD_CONTROL_SENSORS_ENABLED uint32, ONBOARD_CONTROL_SENSORS_HEALTH uint32, LOAD uint16, VOLTAGE_BATTERY uint16, CURRENT_BATTERY int16, DROP_RATE_COMM uint16, ERRORS_COMM uint16, ERRORS_COUNT1 uint16, ERRORS_COUNT2 uint16, ERRORS_COUNT3 uint16, ERRORS_COUNT4 uint16, BATTERY_REMAINING int8) *SysStatus {
	_ = "STUB: not implemented"
	return nil
}

func (*SysStatus) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SysStatus) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SysStatus) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *SysStatus) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *SysStatus) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type SystemTime struct {
	TIME_UNIX_USEC uint64
	TIME_BOOT_MS   uint32
}

func NewSystemTime(TIME_UNIX_USEC uint64, TIME_BOOT_MS uint32) *SystemTime {
	_ = "STUB: not implemented"
	return nil
}

func (*SystemTime) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SystemTime) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SystemTime) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *SystemTime) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *SystemTime) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type Ping struct {
	TIME_USEC        uint64
	SEQ              uint32
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
}

func NewPing(TIME_USEC uint64, SEQ uint32, TARGET_SYSTEM uint8, TARGET_COMPONENT uint8) *Ping {
	_ = "STUB: not implemented"
	return nil
}

func (*Ping) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*Ping) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*Ping) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *Ping) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *Ping) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type ChangeOperatorControl struct {
	TARGET_SYSTEM   uint8
	CONTROL_REQUEST uint8
	VERSION         uint8
	PASSKEY         [25]uint8
}

func NewChangeOperatorControl(TARGET_SYSTEM uint8, CONTROL_REQUEST uint8, VERSION uint8, PASSKEY [25]uint8) *ChangeOperatorControl {
	_ = "STUB: not implemented"
	return nil
}

func (*ChangeOperatorControl) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ChangeOperatorControl) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ChangeOperatorControl) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *ChangeOperatorControl) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *ChangeOperatorControl) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_CHANGE_OPERATOR_CONTROL_FIELD_passkey_LEN = 25
)

type ChangeOperatorControlAck struct {
	GCS_SYSTEM_ID   uint8
	CONTROL_REQUEST uint8
	ACK             uint8
}

func NewChangeOperatorControlAck(GCS_SYSTEM_ID uint8, CONTROL_REQUEST uint8, ACK uint8) *ChangeOperatorControlAck {
	_ = "STUB: not implemented"
	return nil
}

func (*ChangeOperatorControlAck) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ChangeOperatorControlAck) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ChangeOperatorControlAck) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *ChangeOperatorControlAck) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *ChangeOperatorControlAck) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type AuthKey struct {
	KEY [32]uint8
}

func NewAuthKey(KEY [32]uint8) *AuthKey { _ = "STUB: not implemented"; return nil }

func (*AuthKey) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*AuthKey) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*AuthKey) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *AuthKey) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *AuthKey) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_AUTH_KEY_FIELD_key_LEN = 32
)

type SetMode struct {
	CUSTOM_MODE   uint32
	TARGET_SYSTEM uint8
	BASE_MODE     uint8
}

func NewSetMode(CUSTOM_MODE uint32, TARGET_SYSTEM uint8, BASE_MODE uint8) *SetMode {
	_ = "STUB: not implemented"
	return nil
}

func (*SetMode) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SetMode) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SetMode) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *SetMode) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *SetMode) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type ParamRequestRead struct {
	PARAM_INDEX      int16
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
	PARAM_ID         [16]uint8
}

func NewParamRequestRead(PARAM_INDEX int16, TARGET_SYSTEM uint8, TARGET_COMPONENT uint8, PARAM_ID [16]uint8) *ParamRequestRead {
	_ = "STUB: not implemented"
	return nil
}

func (*ParamRequestRead) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ParamRequestRead) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ParamRequestRead) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *ParamRequestRead) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *ParamRequestRead) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_PARAM_REQUEST_READ_FIELD_param_id_LEN = 16
)

type ParamRequestList struct {
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
}

func NewParamRequestList(TARGET_SYSTEM uint8, TARGET_COMPONENT uint8) *ParamRequestList {
	_ = "STUB: not implemented"
	return nil
}

func (*ParamRequestList) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ParamRequestList) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ParamRequestList) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *ParamRequestList) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *ParamRequestList) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type ParamValue struct {
	PARAM_VALUE float32
	PARAM_COUNT uint16
	PARAM_INDEX uint16
	PARAM_ID    [16]uint8
	PARAM_TYPE  uint8
}

func NewParamValue(PARAM_VALUE float32, PARAM_COUNT uint16, PARAM_INDEX uint16, PARAM_ID [16]uint8, PARAM_TYPE uint8) *ParamValue {
	_ = "STUB: not implemented"
	return nil
}

func (*ParamValue) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ParamValue) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ParamValue) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *ParamValue) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *ParamValue) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_PARAM_VALUE_FIELD_param_id_LEN = 16
)

type ParamSet struct {
	PARAM_VALUE      float32
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
	PARAM_ID         [16]uint8
	PARAM_TYPE       uint8
}

func NewParamSet(PARAM_VALUE float32, TARGET_SYSTEM uint8, TARGET_COMPONENT uint8, PARAM_ID [16]uint8, PARAM_TYPE uint8) *ParamSet {
	_ = "STUB: not implemented"
	return nil
}

func (*ParamSet) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ParamSet) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ParamSet) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *ParamSet) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *ParamSet) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_PARAM_SET_FIELD_param_id_LEN = 16
)

type GpsRawInt struct {
	TIME_USEC          uint64
	LAT                int32
	LON                int32
	ALT                int32
	EPH                uint16
	EPV                uint16
	VEL                uint16
	COG                uint16
	FIX_TYPE           uint8
	SATELLITES_VISIBLE uint8
}

func NewGpsRawInt(TIME_USEC uint64, LAT int32, LON int32, ALT int32, EPH uint16, EPV uint16, VEL uint16, COG uint16, FIX_TYPE uint8, SATELLITES_VISIBLE uint8) *GpsRawInt {
	_ = "STUB: not implemented"
	return nil
}

func (*GpsRawInt) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*GpsRawInt) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*GpsRawInt) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *GpsRawInt) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *GpsRawInt) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type GpsStatus struct {
	SATELLITES_VISIBLE  uint8
	SATELLITE_PRN       [20]uint8
	SATELLITE_USED      [20]uint8
	SATELLITE_ELEVATION [20]uint8
	SATELLITE_AZIMUTH   [20]uint8
	SATELLITE_SNR       [20]uint8
}

func NewGpsStatus(SATELLITES_VISIBLE uint8, SATELLITE_PRN [20]uint8, SATELLITE_USED [20]uint8, SATELLITE_ELEVATION [20]uint8, SATELLITE_AZIMUTH [20]uint8, SATELLITE_SNR [20]uint8) *GpsStatus {
	_ = "STUB: not implemented"
	return nil
}

func (*GpsStatus) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*GpsStatus) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*GpsStatus) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *GpsStatus) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *GpsStatus) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_GPS_STATUS_FIELD_satellite_prn_LEN       = 20
	MAVLINK_MSG_GPS_STATUS_FIELD_satellite_used_LEN      = 20
	MAVLINK_MSG_GPS_STATUS_FIELD_satellite_elevation_LEN = 20
	MAVLINK_MSG_GPS_STATUS_FIELD_satellite_azimuth_LEN   = 20
	MAVLINK_MSG_GPS_STATUS_FIELD_satellite_snr_LEN       = 20
)

type ScaledImu struct {
	TIME_BOOT_MS uint32
	XACC         int16
	YACC         int16
	ZACC         int16
	XGYRO        int16
	YGYRO        int16
	ZGYRO        int16
	XMAG         int16
	YMAG         int16
	ZMAG         int16
}

func NewScaledImu(TIME_BOOT_MS uint32, XACC int16, YACC int16, ZACC int16, XGYRO int16, YGYRO int16, ZGYRO int16, XMAG int16, YMAG int16, ZMAG int16) *ScaledImu {
	_ = "STUB: not implemented"
	return nil
}

func (*ScaledImu) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ScaledImu) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ScaledImu) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *ScaledImu) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *ScaledImu) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type RawImu struct {
	TIME_USEC uint64
	XACC      int16
	YACC      int16
	ZACC      int16
	XGYRO     int16
	YGYRO     int16
	ZGYRO     int16
	XMAG      int16
	YMAG      int16
	ZMAG      int16
}

func NewRawImu(TIME_USEC uint64, XACC int16, YACC int16, ZACC int16, XGYRO int16, YGYRO int16, ZGYRO int16, XMAG int16, YMAG int16, ZMAG int16) *RawImu {
	_ = "STUB: not implemented"
	return nil
}

func (*RawImu) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RawImu) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RawImu) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *RawImu) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *RawImu) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type RawPressure struct {
	TIME_USEC   uint64
	PRESS_ABS   int16
	PRESS_DIFF1 int16
	PRESS_DIFF2 int16
	TEMPERATURE int16
}

func NewRawPressure(TIME_USEC uint64, PRESS_ABS int16, PRESS_DIFF1 int16, PRESS_DIFF2 int16, TEMPERATURE int16) *RawPressure {
	_ = "STUB: not implemented"
	return nil
}

func (*RawPressure) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RawPressure) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RawPressure) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *RawPressure) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *RawPressure) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type ScaledPressure struct {
	TIME_BOOT_MS uint32
	PRESS_ABS    float32
	PRESS_DIFF   float32
	TEMPERATURE  int16
}

func NewScaledPressure(TIME_BOOT_MS uint32, PRESS_ABS float32, PRESS_DIFF float32, TEMPERATURE int16) *ScaledPressure {
	_ = "STUB: not implemented"
	return nil
}

func (*ScaledPressure) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ScaledPressure) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ScaledPressure) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *ScaledPressure) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *ScaledPressure) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type Attitude struct {
	TIME_BOOT_MS uint32
	ROLL         float32
	PITCH        float32
	YAW          float32
	ROLLSPEED    float32
	PITCHSPEED   float32
	YAWSPEED     float32
}

func NewAttitude(TIME_BOOT_MS uint32, ROLL float32, PITCH float32, YAW float32, ROLLSPEED float32, PITCHSPEED float32, YAWSPEED float32) *Attitude {
	_ = "STUB: not implemented"
	return nil
}

func (*Attitude) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*Attitude) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*Attitude) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *Attitude) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *Attitude) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type AttitudeQuaternion struct {
	TIME_BOOT_MS uint32
	Q1           float32
	Q2           float32
	Q3           float32
	Q4           float32
	ROLLSPEED    float32
	PITCHSPEED   float32
	YAWSPEED     float32
}

func NewAttitudeQuaternion(TIME_BOOT_MS uint32, Q1 float32, Q2 float32, Q3 float32, Q4 float32, ROLLSPEED float32, PITCHSPEED float32, YAWSPEED float32) *AttitudeQuaternion {
	_ = "STUB: not implemented"
	return nil
}

func (*AttitudeQuaternion) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*AttitudeQuaternion) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*AttitudeQuaternion) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *AttitudeQuaternion) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *AttitudeQuaternion) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type LocalPositionNed struct {
	TIME_BOOT_MS uint32
	X            float32
	Y            float32
	Z            float32
	VX           float32
	VY           float32
	VZ           float32
}

func NewLocalPositionNed(TIME_BOOT_MS uint32, X float32, Y float32, Z float32, VX float32, VY float32, VZ float32) *LocalPositionNed {
	_ = "STUB: not implemented"
	return nil
}

func (*LocalPositionNed) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*LocalPositionNed) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*LocalPositionNed) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *LocalPositionNed) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *LocalPositionNed) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type GlobalPositionInt struct {
	TIME_BOOT_MS uint32
	LAT          int32
	LON          int32
	ALT          int32
	RELATIVE_ALT int32
	VX           int16
	VY           int16
	VZ           int16
	HDG          uint16
}

func NewGlobalPositionInt(TIME_BOOT_MS uint32, LAT int32, LON int32, ALT int32, RELATIVE_ALT int32, VX int16, VY int16, VZ int16, HDG uint16) *GlobalPositionInt {
	_ = "STUB: not implemented"
	return nil
}

func (*GlobalPositionInt) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*GlobalPositionInt) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*GlobalPositionInt) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *GlobalPositionInt) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *GlobalPositionInt) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type RcChannelsScaled struct {
	TIME_BOOT_MS uint32
	CHAN1_SCALED int16
	CHAN2_SCALED int16
	CHAN3_SCALED int16
	CHAN4_SCALED int16
	CHAN5_SCALED int16
	CHAN6_SCALED int16
	CHAN7_SCALED int16
	CHAN8_SCALED int16
	PORT         uint8
	RSSI         uint8
}

func NewRcChannelsScaled(TIME_BOOT_MS uint32, CHAN1_SCALED int16, CHAN2_SCALED int16, CHAN3_SCALED int16, CHAN4_SCALED int16, CHAN5_SCALED int16, CHAN6_SCALED int16, CHAN7_SCALED int16, CHAN8_SCALED int16, PORT uint8, RSSI uint8) *RcChannelsScaled {
	_ = "STUB: not implemented"
	return nil
}

func (*RcChannelsScaled) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RcChannelsScaled) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RcChannelsScaled) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *RcChannelsScaled) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *RcChannelsScaled) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type RcChannelsRaw struct {
	TIME_BOOT_MS uint32
	CHAN1_RAW    uint16
	CHAN2_RAW    uint16
	CHAN3_RAW    uint16
	CHAN4_RAW    uint16
	CHAN5_RAW    uint16
	CHAN6_RAW    uint16
	CHAN7_RAW    uint16
	CHAN8_RAW    uint16
	PORT         uint8
	RSSI         uint8
}

func NewRcChannelsRaw(TIME_BOOT_MS uint32, CHAN1_RAW uint16, CHAN2_RAW uint16, CHAN3_RAW uint16, CHAN4_RAW uint16, CHAN5_RAW uint16, CHAN6_RAW uint16, CHAN7_RAW uint16, CHAN8_RAW uint16, PORT uint8, RSSI uint8) *RcChannelsRaw {
	_ = "STUB: not implemented"
	return nil
}

func (*RcChannelsRaw) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RcChannelsRaw) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RcChannelsRaw) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *RcChannelsRaw) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *RcChannelsRaw) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type ServoOutputRaw struct {
	TIME_USEC  uint32
	SERVO1_RAW uint16
	SERVO2_RAW uint16
	SERVO3_RAW uint16
	SERVO4_RAW uint16
	SERVO5_RAW uint16
	SERVO6_RAW uint16
	SERVO7_RAW uint16
	SERVO8_RAW uint16
	PORT       uint8
}

func NewServoOutputRaw(TIME_USEC uint32, SERVO1_RAW uint16, SERVO2_RAW uint16, SERVO3_RAW uint16, SERVO4_RAW uint16, SERVO5_RAW uint16, SERVO6_RAW uint16, SERVO7_RAW uint16, SERVO8_RAW uint16, PORT uint8) *ServoOutputRaw {
	_ = "STUB: not implemented"
	return nil
}

func (*ServoOutputRaw) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ServoOutputRaw) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ServoOutputRaw) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *ServoOutputRaw) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *ServoOutputRaw) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type MissionRequestPartialList struct {
	START_INDEX      int16
	END_INDEX        int16
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
}

func NewMissionRequestPartialList(START_INDEX int16, END_INDEX int16, TARGET_SYSTEM uint8, TARGET_COMPONENT uint8) *MissionRequestPartialList {
	_ = "STUB: not implemented"
	return nil
}

func (*MissionRequestPartialList) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionRequestPartialList) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionRequestPartialList) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *MissionRequestPartialList) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *MissionRequestPartialList) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type MissionWritePartialList struct {
	START_INDEX      int16
	END_INDEX        int16
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
}

func NewMissionWritePartialList(START_INDEX int16, END_INDEX int16, TARGET_SYSTEM uint8, TARGET_COMPONENT uint8) *MissionWritePartialList {
	_ = "STUB: not implemented"
	return nil
}

func (*MissionWritePartialList) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionWritePartialList) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionWritePartialList) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *MissionWritePartialList) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *MissionWritePartialList) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type MissionItem struct {
	PARAM1           float32
	PARAM2           float32
	PARAM3           float32
	PARAM4           float32
	X                float32
	Y                float32
	Z                float32
	SEQ              uint16
	COMMAND          uint16
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
	FRAME            uint8
	CURRENT          uint8
	AUTOCONTINUE     uint8
}

func NewMissionItem(PARAM1 float32, PARAM2 float32, PARAM3 float32, PARAM4 float32, X float32, Y float32, Z float32, SEQ uint16, COMMAND uint16, TARGET_SYSTEM uint8, TARGET_COMPONENT uint8, FRAME uint8, CURRENT uint8, AUTOCONTINUE uint8) *MissionItem {
	_ = "STUB: not implemented"
	return nil
}

func (*MissionItem) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionItem) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionItem) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *MissionItem) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *MissionItem) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type MissionRequest struct {
	SEQ              uint16
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
}

func NewMissionRequest(SEQ uint16, TARGET_SYSTEM uint8, TARGET_COMPONENT uint8) *MissionRequest {
	_ = "STUB: not implemented"
	return nil
}

func (*MissionRequest) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionRequest) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionRequest) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *MissionRequest) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *MissionRequest) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type MissionSetCurrent struct {
	SEQ              uint16
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
}

func NewMissionSetCurrent(SEQ uint16, TARGET_SYSTEM uint8, TARGET_COMPONENT uint8) *MissionSetCurrent {
	_ = "STUB: not implemented"
	return nil
}

func (*MissionSetCurrent) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionSetCurrent) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionSetCurrent) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *MissionSetCurrent) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *MissionSetCurrent) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type MissionCurrent struct {
	SEQ uint16
}

func NewMissionCurrent(SEQ uint16) *MissionCurrent { _ = "STUB: not implemented"; return nil }

func (*MissionCurrent) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionCurrent) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionCurrent) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *MissionCurrent) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *MissionCurrent) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type MissionRequestList struct {
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
}

func NewMissionRequestList(TARGET_SYSTEM uint8, TARGET_COMPONENT uint8) *MissionRequestList {
	_ = "STUB: not implemented"
	return nil
}

func (*MissionRequestList) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionRequestList) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionRequestList) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *MissionRequestList) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *MissionRequestList) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type MissionCount struct {
	COUNT            uint16
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
}

func NewMissionCount(COUNT uint16, TARGET_SYSTEM uint8, TARGET_COMPONENT uint8) *MissionCount {
	_ = "STUB: not implemented"
	return nil
}

func (*MissionCount) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionCount) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionCount) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *MissionCount) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *MissionCount) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type MissionClearAll struct {
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
}

func NewMissionClearAll(TARGET_SYSTEM uint8, TARGET_COMPONENT uint8) *MissionClearAll {
	_ = "STUB: not implemented"
	return nil
}

func (*MissionClearAll) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionClearAll) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionClearAll) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *MissionClearAll) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *MissionClearAll) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type MissionItemReached struct {
	SEQ uint16
}

func NewMissionItemReached(SEQ uint16) *MissionItemReached { _ = "STUB: not implemented"; return nil }

func (*MissionItemReached) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionItemReached) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionItemReached) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *MissionItemReached) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *MissionItemReached) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type MissionAck struct {
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
	TYPE             uint8
}

func NewMissionAck(TARGET_SYSTEM uint8, TARGET_COMPONENT uint8, TYPE uint8) *MissionAck {
	_ = "STUB: not implemented"
	return nil
}

func (*MissionAck) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionAck) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MissionAck) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *MissionAck) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *MissionAck) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type SetGpsGlobalOrigin struct {
	LATITUDE      int32
	LONGITUDE     int32
	ALTITUDE      int32
	TARGET_SYSTEM uint8
}

func NewSetGpsGlobalOrigin(LATITUDE int32, LONGITUDE int32, ALTITUDE int32, TARGET_SYSTEM uint8) *SetGpsGlobalOrigin {
	_ = "STUB: not implemented"
	return nil
}

func (*SetGpsGlobalOrigin) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SetGpsGlobalOrigin) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SetGpsGlobalOrigin) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *SetGpsGlobalOrigin) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *SetGpsGlobalOrigin) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type GpsGlobalOrigin struct {
	LATITUDE  int32
	LONGITUDE int32
	ALTITUDE  int32
}

func NewGpsGlobalOrigin(LATITUDE int32, LONGITUDE int32, ALTITUDE int32) *GpsGlobalOrigin {
	_ = "STUB: not implemented"
	return nil
}

func (*GpsGlobalOrigin) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*GpsGlobalOrigin) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*GpsGlobalOrigin) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *GpsGlobalOrigin) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *GpsGlobalOrigin) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type SetLocalPositionSetpoint struct {
	X                float32
	Y                float32
	Z                float32
	YAW              float32
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
	COORDINATE_FRAME uint8
}

func NewSetLocalPositionSetpoint(X float32, Y float32, Z float32, YAW float32, TARGET_SYSTEM uint8, TARGET_COMPONENT uint8, COORDINATE_FRAME uint8) *SetLocalPositionSetpoint {
	_ = "STUB: not implemented"
	return nil
}

func (*SetLocalPositionSetpoint) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SetLocalPositionSetpoint) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SetLocalPositionSetpoint) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *SetLocalPositionSetpoint) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *SetLocalPositionSetpoint) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type LocalPositionSetpoint struct {
	X                float32
	Y                float32
	Z                float32
	YAW              float32
	COORDINATE_FRAME uint8
}

func NewLocalPositionSetpoint(X float32, Y float32, Z float32, YAW float32, COORDINATE_FRAME uint8) *LocalPositionSetpoint {
	_ = "STUB: not implemented"
	return nil
}

func (*LocalPositionSetpoint) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*LocalPositionSetpoint) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*LocalPositionSetpoint) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *LocalPositionSetpoint) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *LocalPositionSetpoint) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type GlobalPositionSetpointInt struct {
	LATITUDE         int32
	LONGITUDE        int32
	ALTITUDE         int32
	YAW              int16
	COORDINATE_FRAME uint8
}

func NewGlobalPositionSetpointInt(LATITUDE int32, LONGITUDE int32, ALTITUDE int32, YAW int16, COORDINATE_FRAME uint8) *GlobalPositionSetpointInt {
	_ = "STUB: not implemented"
	return nil
}

func (*GlobalPositionSetpointInt) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*GlobalPositionSetpointInt) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*GlobalPositionSetpointInt) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *GlobalPositionSetpointInt) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *GlobalPositionSetpointInt) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type SetGlobalPositionSetpointInt struct {
	LATITUDE         int32
	LONGITUDE        int32
	ALTITUDE         int32
	YAW              int16
	COORDINATE_FRAME uint8
}

func NewSetGlobalPositionSetpointInt(LATITUDE int32, LONGITUDE int32, ALTITUDE int32, YAW int16, COORDINATE_FRAME uint8) *SetGlobalPositionSetpointInt {
	_ = "STUB: not implemented"
	return nil
}

func (*SetGlobalPositionSetpointInt) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SetGlobalPositionSetpointInt) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SetGlobalPositionSetpointInt) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *SetGlobalPositionSetpointInt) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *SetGlobalPositionSetpointInt) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type SafetySetAllowedArea struct {
	P1X              float32
	P1Y              float32
	P1Z              float32
	P2X              float32
	P2Y              float32
	P2Z              float32
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
	FRAME            uint8
}

func NewSafetySetAllowedArea(P1X float32, P1Y float32, P1Z float32, P2X float32, P2Y float32, P2Z float32, TARGET_SYSTEM uint8, TARGET_COMPONENT uint8, FRAME uint8) *SafetySetAllowedArea {
	_ = "STUB: not implemented"
	return nil
}

func (*SafetySetAllowedArea) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SafetySetAllowedArea) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SafetySetAllowedArea) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *SafetySetAllowedArea) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *SafetySetAllowedArea) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type SafetyAllowedArea struct {
	P1X   float32
	P1Y   float32
	P1Z   float32
	P2X   float32
	P2Y   float32
	P2Z   float32
	FRAME uint8
}

func NewSafetyAllowedArea(P1X float32, P1Y float32, P1Z float32, P2X float32, P2Y float32, P2Z float32, FRAME uint8) *SafetyAllowedArea {
	_ = "STUB: not implemented"
	return nil
}

func (*SafetyAllowedArea) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SafetyAllowedArea) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SafetyAllowedArea) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *SafetyAllowedArea) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *SafetyAllowedArea) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type SetRollPitchYawThrust struct {
	ROLL             float32
	PITCH            float32
	YAW              float32
	THRUST           float32
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
}

func NewSetRollPitchYawThrust(ROLL float32, PITCH float32, YAW float32, THRUST float32, TARGET_SYSTEM uint8, TARGET_COMPONENT uint8) *SetRollPitchYawThrust {
	_ = "STUB: not implemented"
	return nil
}

func (*SetRollPitchYawThrust) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SetRollPitchYawThrust) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SetRollPitchYawThrust) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *SetRollPitchYawThrust) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *SetRollPitchYawThrust) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type SetRollPitchYawSpeedThrust struct {
	ROLL_SPEED       float32
	PITCH_SPEED      float32
	YAW_SPEED        float32
	THRUST           float32
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
}

func NewSetRollPitchYawSpeedThrust(ROLL_SPEED float32, PITCH_SPEED float32, YAW_SPEED float32, THRUST float32, TARGET_SYSTEM uint8, TARGET_COMPONENT uint8) *SetRollPitchYawSpeedThrust {
	_ = "STUB: not implemented"
	return nil
}

func (*SetRollPitchYawSpeedThrust) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SetRollPitchYawSpeedThrust) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SetRollPitchYawSpeedThrust) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *SetRollPitchYawSpeedThrust) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *SetRollPitchYawSpeedThrust) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type RollPitchYawThrustSetpoint struct {
	TIME_BOOT_MS uint32
	ROLL         float32
	PITCH        float32
	YAW          float32
	THRUST       float32
}

func NewRollPitchYawThrustSetpoint(TIME_BOOT_MS uint32, ROLL float32, PITCH float32, YAW float32, THRUST float32) *RollPitchYawThrustSetpoint {
	_ = "STUB: not implemented"
	return nil
}

func (*RollPitchYawThrustSetpoint) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RollPitchYawThrustSetpoint) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RollPitchYawThrustSetpoint) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *RollPitchYawThrustSetpoint) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *RollPitchYawThrustSetpoint) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type RollPitchYawSpeedThrustSetpoint struct {
	TIME_BOOT_MS uint32
	ROLL_SPEED   float32
	PITCH_SPEED  float32
	YAW_SPEED    float32
	THRUST       float32
}

func NewRollPitchYawSpeedThrustSetpoint(TIME_BOOT_MS uint32, ROLL_SPEED float32, PITCH_SPEED float32, YAW_SPEED float32, THRUST float32) *RollPitchYawSpeedThrustSetpoint {
	_ = "STUB: not implemented"
	return nil
}

func (*RollPitchYawSpeedThrustSetpoint) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RollPitchYawSpeedThrustSetpoint) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RollPitchYawSpeedThrustSetpoint) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *RollPitchYawSpeedThrustSetpoint) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *RollPitchYawSpeedThrustSetpoint) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type SetQuadMotorsSetpoint struct {
	MOTOR_FRONT_NW uint16
	MOTOR_RIGHT_NE uint16
	MOTOR_BACK_SE  uint16
	MOTOR_LEFT_SW  uint16
	TARGET_SYSTEM  uint8
}

func NewSetQuadMotorsSetpoint(MOTOR_FRONT_NW uint16, MOTOR_RIGHT_NE uint16, MOTOR_BACK_SE uint16, MOTOR_LEFT_SW uint16, TARGET_SYSTEM uint8) *SetQuadMotorsSetpoint {
	_ = "STUB: not implemented"
	return nil
}

func (*SetQuadMotorsSetpoint) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SetQuadMotorsSetpoint) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SetQuadMotorsSetpoint) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *SetQuadMotorsSetpoint) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *SetQuadMotorsSetpoint) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type SetQuadSwarmRollPitchYawThrust struct {
	ROLL   [4]int16
	PITCH  [4]int16
	YAW    [4]int16
	THRUST [4]uint16
	GROUP  uint8
	MODE   uint8
}

func NewSetQuadSwarmRollPitchYawThrust(ROLL [4]int16, PITCH [4]int16, YAW [4]int16, THRUST [4]uint16, GROUP uint8, MODE uint8) *SetQuadSwarmRollPitchYawThrust {
	_ = "STUB: not implemented"
	return nil
}

func (*SetQuadSwarmRollPitchYawThrust) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SetQuadSwarmRollPitchYawThrust) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SetQuadSwarmRollPitchYawThrust) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *SetQuadSwarmRollPitchYawThrust) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *SetQuadSwarmRollPitchYawThrust) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_SET_QUAD_SWARM_ROLL_PITCH_YAW_THRUST_FIELD_roll_LEN   = 4
	MAVLINK_MSG_SET_QUAD_SWARM_ROLL_PITCH_YAW_THRUST_FIELD_pitch_LEN  = 4
	MAVLINK_MSG_SET_QUAD_SWARM_ROLL_PITCH_YAW_THRUST_FIELD_yaw_LEN    = 4
	MAVLINK_MSG_SET_QUAD_SWARM_ROLL_PITCH_YAW_THRUST_FIELD_thrust_LEN = 4
)

type NavControllerOutput struct {
	NAV_ROLL       float32
	NAV_PITCH      float32
	ALT_ERROR      float32
	ASPD_ERROR     float32
	XTRACK_ERROR   float32
	NAV_BEARING    int16
	TARGET_BEARING int16
	WP_DIST        uint16
}

func NewNavControllerOutput(NAV_ROLL float32, NAV_PITCH float32, ALT_ERROR float32, ASPD_ERROR float32, XTRACK_ERROR float32, NAV_BEARING int16, TARGET_BEARING int16, WP_DIST uint16) *NavControllerOutput {
	_ = "STUB: not implemented"
	return nil
}

func (*NavControllerOutput) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*NavControllerOutput) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*NavControllerOutput) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *NavControllerOutput) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *NavControllerOutput) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type SetQuadSwarmLedRollPitchYawThrust struct {
	ROLL      [4]int16
	PITCH     [4]int16
	YAW       [4]int16
	THRUST    [4]uint16
	GROUP     uint8
	MODE      uint8
	LED_RED   [4]uint8
	LED_BLUE  [4]uint8
	LED_GREEN [4]uint8
}

func NewSetQuadSwarmLedRollPitchYawThrust(ROLL [4]int16, PITCH [4]int16, YAW [4]int16, THRUST [4]uint16, GROUP uint8, MODE uint8, LED_RED [4]uint8, LED_BLUE [4]uint8, LED_GREEN [4]uint8) *SetQuadSwarmLedRollPitchYawThrust {
	_ = "STUB: not implemented"
	return nil
}

func (*SetQuadSwarmLedRollPitchYawThrust) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SetQuadSwarmLedRollPitchYawThrust) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SetQuadSwarmLedRollPitchYawThrust) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *SetQuadSwarmLedRollPitchYawThrust) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *SetQuadSwarmLedRollPitchYawThrust) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_SET_QUAD_SWARM_LED_ROLL_PITCH_YAW_THRUST_FIELD_roll_LEN      = 4
	MAVLINK_MSG_SET_QUAD_SWARM_LED_ROLL_PITCH_YAW_THRUST_FIELD_pitch_LEN     = 4
	MAVLINK_MSG_SET_QUAD_SWARM_LED_ROLL_PITCH_YAW_THRUST_FIELD_yaw_LEN       = 4
	MAVLINK_MSG_SET_QUAD_SWARM_LED_ROLL_PITCH_YAW_THRUST_FIELD_thrust_LEN    = 4
	MAVLINK_MSG_SET_QUAD_SWARM_LED_ROLL_PITCH_YAW_THRUST_FIELD_led_red_LEN   = 4
	MAVLINK_MSG_SET_QUAD_SWARM_LED_ROLL_PITCH_YAW_THRUST_FIELD_led_blue_LEN  = 4
	MAVLINK_MSG_SET_QUAD_SWARM_LED_ROLL_PITCH_YAW_THRUST_FIELD_led_green_LEN = 4
)

type StateCorrection struct {
	XERR     float32
	YERR     float32
	ZERR     float32
	ROLLERR  float32
	PITCHERR float32
	YAWERR   float32
	VXERR    float32
	VYERR    float32
	VZERR    float32
}

func NewStateCorrection(XERR float32, YERR float32, ZERR float32, ROLLERR float32, PITCHERR float32, YAWERR float32, VXERR float32, VYERR float32, VZERR float32) *StateCorrection {
	_ = "STUB: not implemented"
	return nil
}

func (*StateCorrection) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*StateCorrection) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*StateCorrection) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *StateCorrection) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *StateCorrection) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type RcChannels struct {
	TIME_BOOT_MS uint32
	CHAN1_RAW    uint16
	CHAN2_RAW    uint16
	CHAN3_RAW    uint16
	CHAN4_RAW    uint16
	CHAN5_RAW    uint16
	CHAN6_RAW    uint16
	CHAN7_RAW    uint16
	CHAN8_RAW    uint16
	CHAN9_RAW    uint16
	CHAN10_RAW   uint16
	CHAN11_RAW   uint16
	CHAN12_RAW   uint16
	CHAN13_RAW   uint16
	CHAN14_RAW   uint16
	CHAN15_RAW   uint16
	CHAN16_RAW   uint16
	CHAN17_RAW   uint16
	CHAN18_RAW   uint16
	CHANCOUNT    uint8
	RSSI         uint8
}

func NewRcChannels(TIME_BOOT_MS uint32, CHAN1_RAW uint16, CHAN2_RAW uint16, CHAN3_RAW uint16, CHAN4_RAW uint16, CHAN5_RAW uint16, CHAN6_RAW uint16, CHAN7_RAW uint16, CHAN8_RAW uint16, CHAN9_RAW uint16, CHAN10_RAW uint16, CHAN11_RAW uint16, CHAN12_RAW uint16, CHAN13_RAW uint16, CHAN14_RAW uint16, CHAN15_RAW uint16, CHAN16_RAW uint16, CHAN17_RAW uint16, CHAN18_RAW uint16, CHANCOUNT uint8, RSSI uint8) *RcChannels {
	_ = "STUB: not implemented"
	return nil
}

func (*RcChannels) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RcChannels) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RcChannels) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *RcChannels) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *RcChannels) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type RequestDataStream struct {
	REQ_MESSAGE_RATE uint16
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
	REQ_STREAM_ID    uint8
	START_STOP       uint8
}

func NewRequestDataStream(REQ_MESSAGE_RATE uint16, TARGET_SYSTEM uint8, TARGET_COMPONENT uint8, REQ_STREAM_ID uint8, START_STOP uint8) *RequestDataStream {
	_ = "STUB: not implemented"
	return nil
}

func (*RequestDataStream) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RequestDataStream) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RequestDataStream) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *RequestDataStream) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *RequestDataStream) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type DataStream struct {
	MESSAGE_RATE uint16
	STREAM_ID    uint8
	ON_OFF       uint8
}

func NewDataStream(MESSAGE_RATE uint16, STREAM_ID uint8, ON_OFF uint8) *DataStream {
	_ = "STUB: not implemented"
	return nil
}

func (*DataStream) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*DataStream) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*DataStream) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *DataStream) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *DataStream) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type ManualControl struct {
	X       int16
	Y       int16
	Z       int16
	R       int16
	BUTTONS uint16
	TARGET  uint8
}

func NewManualControl(X int16, Y int16, Z int16, R int16, BUTTONS uint16, TARGET uint8) *ManualControl {
	_ = "STUB: not implemented"
	return nil
}

func (*ManualControl) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ManualControl) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ManualControl) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *ManualControl) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *ManualControl) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type RcChannelsOverride struct {
	CHAN1_RAW        uint16
	CHAN2_RAW        uint16
	CHAN3_RAW        uint16
	CHAN4_RAW        uint16
	CHAN5_RAW        uint16
	CHAN6_RAW        uint16
	CHAN7_RAW        uint16
	CHAN8_RAW        uint16
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
}

func NewRcChannelsOverride(CHAN1_RAW uint16, CHAN2_RAW uint16, CHAN3_RAW uint16, CHAN4_RAW uint16, CHAN5_RAW uint16, CHAN6_RAW uint16, CHAN7_RAW uint16, CHAN8_RAW uint16, TARGET_SYSTEM uint8, TARGET_COMPONENT uint8) *RcChannelsOverride {
	_ = "STUB: not implemented"
	return nil
}

func (*RcChannelsOverride) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RcChannelsOverride) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RcChannelsOverride) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *RcChannelsOverride) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *RcChannelsOverride) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type VfrHud struct {
	AIRSPEED    float32
	GROUNDSPEED float32
	ALT         float32
	CLIMB       float32
	HEADING     int16
	THROTTLE    uint16
}

func NewVfrHud(AIRSPEED float32, GROUNDSPEED float32, ALT float32, CLIMB float32, HEADING int16, THROTTLE uint16) *VfrHud {
	_ = "STUB: not implemented"
	return nil
}

func (*VfrHud) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*VfrHud) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*VfrHud) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *VfrHud) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *VfrHud) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type CommandLong struct {
	PARAM1           float32
	PARAM2           float32
	PARAM3           float32
	PARAM4           float32
	PARAM5           float32
	PARAM6           float32
	PARAM7           float32
	COMMAND          uint16
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
	CONFIRMATION     uint8
}

func NewCommandLong(PARAM1 float32, PARAM2 float32, PARAM3 float32, PARAM4 float32, PARAM5 float32, PARAM6 float32, PARAM7 float32, COMMAND uint16, TARGET_SYSTEM uint8, TARGET_COMPONENT uint8, CONFIRMATION uint8) *CommandLong {
	_ = "STUB: not implemented"
	return nil
}

func (*CommandLong) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*CommandLong) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*CommandLong) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *CommandLong) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *CommandLong) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type CommandAck struct {
	COMMAND uint16
	RESULT  uint8
}

func NewCommandAck(COMMAND uint16, RESULT uint8) *CommandAck { _ = "STUB: not implemented"; return nil }

func (*CommandAck) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*CommandAck) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*CommandAck) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *CommandAck) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *CommandAck) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type RollPitchYawRatesThrustSetpoint struct {
	TIME_BOOT_MS uint32
	ROLL_RATE    float32
	PITCH_RATE   float32
	YAW_RATE     float32
	THRUST       float32
}

func NewRollPitchYawRatesThrustSetpoint(TIME_BOOT_MS uint32, ROLL_RATE float32, PITCH_RATE float32, YAW_RATE float32, THRUST float32) *RollPitchYawRatesThrustSetpoint {
	_ = "STUB: not implemented"
	return nil
}

func (*RollPitchYawRatesThrustSetpoint) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RollPitchYawRatesThrustSetpoint) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RollPitchYawRatesThrustSetpoint) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *RollPitchYawRatesThrustSetpoint) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *RollPitchYawRatesThrustSetpoint) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type ManualSetpoint struct {
	TIME_BOOT_MS           uint32
	ROLL                   float32
	PITCH                  float32
	YAW                    float32
	THRUST                 float32
	MODE_SWITCH            uint8
	MANUAL_OVERRIDE_SWITCH uint8
}

func NewManualSetpoint(TIME_BOOT_MS uint32, ROLL float32, PITCH float32, YAW float32, THRUST float32, MODE_SWITCH uint8, MANUAL_OVERRIDE_SWITCH uint8) *ManualSetpoint {
	_ = "STUB: not implemented"
	return nil
}

func (*ManualSetpoint) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ManualSetpoint) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ManualSetpoint) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *ManualSetpoint) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *ManualSetpoint) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type AttitudeSetpointExternal struct {
	TIME_BOOT_MS     uint32
	Q                [4]float32
	BODY_ROLL_RATE   float32
	BODY_PITCH_RATE  float32
	BODY_YAW_RATE    float32
	THRUST           float32
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
	TYPE_MASK        uint8
}

func NewAttitudeSetpointExternal(TIME_BOOT_MS uint32, Q [4]float32, BODY_ROLL_RATE float32, BODY_PITCH_RATE float32, BODY_YAW_RATE float32, THRUST float32, TARGET_SYSTEM uint8, TARGET_COMPONENT uint8, TYPE_MASK uint8) *AttitudeSetpointExternal {
	_ = "STUB: not implemented"
	return nil
}

func (*AttitudeSetpointExternal) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*AttitudeSetpointExternal) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*AttitudeSetpointExternal) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *AttitudeSetpointExternal) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *AttitudeSetpointExternal) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_ATTITUDE_SETPOINT_EXTERNAL_FIELD_q_LEN = 4
)

type LocalNedPositionSetpointExternal struct {
	TIME_BOOT_MS     uint32
	X                float32
	Y                float32
	Z                float32
	VX               float32
	VY               float32
	VZ               float32
	AFX              float32
	AFY              float32
	AFZ              float32
	TYPE_MASK        uint16
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
	COORDINATE_FRAME uint8
}

func NewLocalNedPositionSetpointExternal(TIME_BOOT_MS uint32, X float32, Y float32, Z float32, VX float32, VY float32, VZ float32, AFX float32, AFY float32, AFZ float32, TYPE_MASK uint16, TARGET_SYSTEM uint8, TARGET_COMPONENT uint8, COORDINATE_FRAME uint8) *LocalNedPositionSetpointExternal {
	_ = "STUB: not implemented"
	return nil
}

func (*LocalNedPositionSetpointExternal) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*LocalNedPositionSetpointExternal) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*LocalNedPositionSetpointExternal) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *LocalNedPositionSetpointExternal) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *LocalNedPositionSetpointExternal) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type GlobalPositionSetpointExternalInt struct {
	TIME_BOOT_MS     uint32
	LAT_INT          int32
	LON_INT          int32
	ALT              float32
	VX               float32
	VY               float32
	VZ               float32
	AFX              float32
	AFY              float32
	AFZ              float32
	TYPE_MASK        uint16
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
}

func NewGlobalPositionSetpointExternalInt(TIME_BOOT_MS uint32, LAT_INT int32, LON_INT int32, ALT float32, VX float32, VY float32, VZ float32, AFX float32, AFY float32, AFZ float32, TYPE_MASK uint16, TARGET_SYSTEM uint8, TARGET_COMPONENT uint8) *GlobalPositionSetpointExternalInt {
	_ = "STUB: not implemented"
	return nil
}

func (*GlobalPositionSetpointExternalInt) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*GlobalPositionSetpointExternalInt) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*GlobalPositionSetpointExternalInt) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *GlobalPositionSetpointExternalInt) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *GlobalPositionSetpointExternalInt) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type LocalPositionNedSystemGlobalOffset struct {
	TIME_BOOT_MS uint32
	X            float32
	Y            float32
	Z            float32
	ROLL         float32
	PITCH        float32
	YAW          float32
}

func NewLocalPositionNedSystemGlobalOffset(TIME_BOOT_MS uint32, X float32, Y float32, Z float32, ROLL float32, PITCH float32, YAW float32) *LocalPositionNedSystemGlobalOffset {
	_ = "STUB: not implemented"
	return nil
}

func (*LocalPositionNedSystemGlobalOffset) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*LocalPositionNedSystemGlobalOffset) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*LocalPositionNedSystemGlobalOffset) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *LocalPositionNedSystemGlobalOffset) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *LocalPositionNedSystemGlobalOffset) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type HilState struct {
	TIME_USEC  uint64
	ROLL       float32
	PITCH      float32
	YAW        float32
	ROLLSPEED  float32
	PITCHSPEED float32
	YAWSPEED   float32
	LAT        int32
	LON        int32
	ALT        int32
	VX         int16
	VY         int16
	VZ         int16
	XACC       int16
	YACC       int16
	ZACC       int16
}

func NewHilState(TIME_USEC uint64, ROLL float32, PITCH float32, YAW float32, ROLLSPEED float32, PITCHSPEED float32, YAWSPEED float32, LAT int32, LON int32, ALT int32, VX int16, VY int16, VZ int16, XACC int16, YACC int16, ZACC int16) *HilState {
	_ = "STUB: not implemented"
	return nil
}

func (*HilState) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*HilState) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*HilState) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *HilState) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *HilState) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type HilControls struct {
	TIME_USEC      uint64
	ROLL_AILERONS  float32
	PITCH_ELEVATOR float32
	YAW_RUDDER     float32
	THROTTLE       float32
	AUX1           float32
	AUX2           float32
	AUX3           float32
	AUX4           float32
	MODE           uint8
	NAV_MODE       uint8
}

func NewHilControls(TIME_USEC uint64, ROLL_AILERONS float32, PITCH_ELEVATOR float32, YAW_RUDDER float32, THROTTLE float32, AUX1 float32, AUX2 float32, AUX3 float32, AUX4 float32, MODE uint8, NAV_MODE uint8) *HilControls {
	_ = "STUB: not implemented"
	return nil
}

func (*HilControls) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*HilControls) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*HilControls) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *HilControls) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *HilControls) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type HilRcInputsRaw struct {
	TIME_USEC  uint64
	CHAN1_RAW  uint16
	CHAN2_RAW  uint16
	CHAN3_RAW  uint16
	CHAN4_RAW  uint16
	CHAN5_RAW  uint16
	CHAN6_RAW  uint16
	CHAN7_RAW  uint16
	CHAN8_RAW  uint16
	CHAN9_RAW  uint16
	CHAN10_RAW uint16
	CHAN11_RAW uint16
	CHAN12_RAW uint16
	RSSI       uint8
}

func NewHilRcInputsRaw(TIME_USEC uint64, CHAN1_RAW uint16, CHAN2_RAW uint16, CHAN3_RAW uint16, CHAN4_RAW uint16, CHAN5_RAW uint16, CHAN6_RAW uint16, CHAN7_RAW uint16, CHAN8_RAW uint16, CHAN9_RAW uint16, CHAN10_RAW uint16, CHAN11_RAW uint16, CHAN12_RAW uint16, RSSI uint8) *HilRcInputsRaw {
	_ = "STUB: not implemented"
	return nil
}

func (*HilRcInputsRaw) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*HilRcInputsRaw) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*HilRcInputsRaw) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *HilRcInputsRaw) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *HilRcInputsRaw) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type OpticalFlow struct {
	TIME_USEC       uint64
	FLOW_COMP_M_X   float32
	FLOW_COMP_M_Y   float32
	GROUND_DISTANCE float32
	FLOW_X          int16
	FLOW_Y          int16
	SENSOR_ID       uint8
	QUALITY         uint8
}

func NewOpticalFlow(TIME_USEC uint64, FLOW_COMP_M_X float32, FLOW_COMP_M_Y float32, GROUND_DISTANCE float32, FLOW_X int16, FLOW_Y int16, SENSOR_ID uint8, QUALITY uint8) *OpticalFlow {
	_ = "STUB: not implemented"
	return nil
}

func (*OpticalFlow) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*OpticalFlow) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*OpticalFlow) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *OpticalFlow) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *OpticalFlow) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type GlobalVisionPositionEstimate struct {
	USEC  uint64
	X     float32
	Y     float32
	Z     float32
	ROLL  float32
	PITCH float32
	YAW   float32
}

func NewGlobalVisionPositionEstimate(USEC uint64, X float32, Y float32, Z float32, ROLL float32, PITCH float32, YAW float32) *GlobalVisionPositionEstimate {
	_ = "STUB: not implemented"
	return nil
}

func (*GlobalVisionPositionEstimate) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*GlobalVisionPositionEstimate) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*GlobalVisionPositionEstimate) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *GlobalVisionPositionEstimate) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *GlobalVisionPositionEstimate) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type VisionPositionEstimate struct {
	USEC  uint64
	X     float32
	Y     float32
	Z     float32
	ROLL  float32
	PITCH float32
	YAW   float32
}

func NewVisionPositionEstimate(USEC uint64, X float32, Y float32, Z float32, ROLL float32, PITCH float32, YAW float32) *VisionPositionEstimate {
	_ = "STUB: not implemented"
	return nil
}

func (*VisionPositionEstimate) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*VisionPositionEstimate) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*VisionPositionEstimate) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *VisionPositionEstimate) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *VisionPositionEstimate) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type VisionSpeedEstimate struct {
	USEC uint64
	X    float32
	Y    float32
	Z    float32
}

func NewVisionSpeedEstimate(USEC uint64, X float32, Y float32, Z float32) *VisionSpeedEstimate {
	_ = "STUB: not implemented"
	return nil
}

func (*VisionSpeedEstimate) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*VisionSpeedEstimate) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*VisionSpeedEstimate) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *VisionSpeedEstimate) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *VisionSpeedEstimate) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type ViconPositionEstimate struct {
	USEC  uint64
	X     float32
	Y     float32
	Z     float32
	ROLL  float32
	PITCH float32
	YAW   float32
}

func NewViconPositionEstimate(USEC uint64, X float32, Y float32, Z float32, ROLL float32, PITCH float32, YAW float32) *ViconPositionEstimate {
	_ = "STUB: not implemented"
	return nil
}

func (*ViconPositionEstimate) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ViconPositionEstimate) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ViconPositionEstimate) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *ViconPositionEstimate) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *ViconPositionEstimate) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type HighresImu struct {
	TIME_USEC      uint64
	XACC           float32
	YACC           float32
	ZACC           float32
	XGYRO          float32
	YGYRO          float32
	ZGYRO          float32
	XMAG           float32
	YMAG           float32
	ZMAG           float32
	ABS_PRESSURE   float32
	DIFF_PRESSURE  float32
	PRESSURE_ALT   float32
	TEMPERATURE    float32
	FIELDS_UPDATED uint16
}

func NewHighresImu(TIME_USEC uint64, XACC float32, YACC float32, ZACC float32, XGYRO float32, YGYRO float32, ZGYRO float32, XMAG float32, YMAG float32, ZMAG float32, ABS_PRESSURE float32, DIFF_PRESSURE float32, PRESSURE_ALT float32, TEMPERATURE float32, FIELDS_UPDATED uint16) *HighresImu {
	_ = "STUB: not implemented"
	return nil
}

func (*HighresImu) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*HighresImu) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*HighresImu) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *HighresImu) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *HighresImu) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type OmnidirectionalFlow struct {
	TIME_USEC        uint64
	FRONT_DISTANCE_M float32
	LEFT             [10]int16
	RIGHT            [10]int16
	SENSOR_ID        uint8
	QUALITY          uint8
}

func NewOmnidirectionalFlow(TIME_USEC uint64, FRONT_DISTANCE_M float32, LEFT [10]int16, RIGHT [10]int16, SENSOR_ID uint8, QUALITY uint8) *OmnidirectionalFlow {
	_ = "STUB: not implemented"
	return nil
}

func (*OmnidirectionalFlow) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*OmnidirectionalFlow) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*OmnidirectionalFlow) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *OmnidirectionalFlow) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *OmnidirectionalFlow) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_OMNIDIRECTIONAL_FLOW_FIELD_left_LEN  = 10
	MAVLINK_MSG_OMNIDIRECTIONAL_FLOW_FIELD_right_LEN = 10
)

type HilSensor struct {
	TIME_USEC      uint64
	XACC           float32
	YACC           float32
	ZACC           float32
	XGYRO          float32
	YGYRO          float32
	ZGYRO          float32
	XMAG           float32
	YMAG           float32
	ZMAG           float32
	ABS_PRESSURE   float32
	DIFF_PRESSURE  float32
	PRESSURE_ALT   float32
	TEMPERATURE    float32
	FIELDS_UPDATED uint32
}

func NewHilSensor(TIME_USEC uint64, XACC float32, YACC float32, ZACC float32, XGYRO float32, YGYRO float32, ZGYRO float32, XMAG float32, YMAG float32, ZMAG float32, ABS_PRESSURE float32, DIFF_PRESSURE float32, PRESSURE_ALT float32, TEMPERATURE float32, FIELDS_UPDATED uint32) *HilSensor {
	_ = "STUB: not implemented"
	return nil
}

func (*HilSensor) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*HilSensor) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*HilSensor) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *HilSensor) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *HilSensor) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type SimState struct {
	Q1           float32
	Q2           float32
	Q3           float32
	Q4           float32
	ROLL         float32
	PITCH        float32
	YAW          float32
	XACC         float32
	YACC         float32
	ZACC         float32
	XGYRO        float32
	YGYRO        float32
	ZGYRO        float32
	LAT          float32
	LON          float32
	ALT          float32
	STD_DEV_HORZ float32
	STD_DEV_VERT float32
	VN           float32
	VE           float32
	VD           float32
}

func NewSimState(Q1 float32, Q2 float32, Q3 float32, Q4 float32, ROLL float32, PITCH float32, YAW float32, XACC float32, YACC float32, ZACC float32, XGYRO float32, YGYRO float32, ZGYRO float32, LAT float32, LON float32, ALT float32, STD_DEV_HORZ float32, STD_DEV_VERT float32, VN float32, VE float32, VD float32) *SimState {
	_ = "STUB: not implemented"
	return nil
}

func (*SimState) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SimState) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SimState) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *SimState) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *SimState) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type RadioStatus struct {
	RXERRORS uint16
	FIXED    uint16
	RSSI     uint8
	REMRSSI  uint8
	TXBUF    uint8
	NOISE    uint8
	REMNOISE uint8
}

func NewRadioStatus(RXERRORS uint16, FIXED uint16, RSSI uint8, REMRSSI uint8, TXBUF uint8, NOISE uint8, REMNOISE uint8) *RadioStatus {
	_ = "STUB: not implemented"
	return nil
}

func (*RadioStatus) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RadioStatus) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*RadioStatus) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *RadioStatus) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *RadioStatus) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type FileTransferStart struct {
	TRANSFER_UID uint64
	FILE_SIZE    uint32
	DEST_PATH    [240]uint8
	DIRECTION    uint8
	FLAGS        uint8
}

func NewFileTransferStart(TRANSFER_UID uint64, FILE_SIZE uint32, DEST_PATH [240]uint8, DIRECTION uint8, FLAGS uint8) *FileTransferStart {
	_ = "STUB: not implemented"
	return nil
}

func (*FileTransferStart) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*FileTransferStart) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*FileTransferStart) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *FileTransferStart) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *FileTransferStart) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_FILE_TRANSFER_START_FIELD_dest_path_LEN = 240
)

type FileTransferDirList struct {
	TRANSFER_UID uint64
	DIR_PATH     [240]uint8
	FLAGS        uint8
}

func NewFileTransferDirList(TRANSFER_UID uint64, DIR_PATH [240]uint8, FLAGS uint8) *FileTransferDirList {
	_ = "STUB: not implemented"
	return nil
}

func (*FileTransferDirList) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*FileTransferDirList) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*FileTransferDirList) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *FileTransferDirList) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *FileTransferDirList) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_FILE_TRANSFER_DIR_LIST_FIELD_dir_path_LEN = 240
)

type FileTransferRes struct {
	TRANSFER_UID uint64
	RESULT       uint8
}

func NewFileTransferRes(TRANSFER_UID uint64, RESULT uint8) *FileTransferRes {
	_ = "STUB: not implemented"
	return nil
}

func (*FileTransferRes) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*FileTransferRes) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*FileTransferRes) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *FileTransferRes) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *FileTransferRes) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type HilGps struct {
	TIME_USEC          uint64
	LAT                int32
	LON                int32
	ALT                int32
	EPH                uint16
	EPV                uint16
	VEL                uint16
	VN                 int16
	VE                 int16
	VD                 int16
	COG                uint16
	FIX_TYPE           uint8
	SATELLITES_VISIBLE uint8
}

func NewHilGps(TIME_USEC uint64, LAT int32, LON int32, ALT int32, EPH uint16, EPV uint16, VEL uint16, VN int16, VE int16, VD int16, COG uint16, FIX_TYPE uint8, SATELLITES_VISIBLE uint8) *HilGps {
	_ = "STUB: not implemented"
	return nil
}

func (*HilGps) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*HilGps) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*HilGps) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *HilGps) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *HilGps) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type HilOpticalFlow struct {
	TIME_USEC       uint64
	FLOW_COMP_M_X   float32
	FLOW_COMP_M_Y   float32
	GROUND_DISTANCE float32
	FLOW_X          int16
	FLOW_Y          int16
	SENSOR_ID       uint8
	QUALITY         uint8
}

func NewHilOpticalFlow(TIME_USEC uint64, FLOW_COMP_M_X float32, FLOW_COMP_M_Y float32, GROUND_DISTANCE float32, FLOW_X int16, FLOW_Y int16, SENSOR_ID uint8, QUALITY uint8) *HilOpticalFlow {
	_ = "STUB: not implemented"
	return nil
}

func (*HilOpticalFlow) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*HilOpticalFlow) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*HilOpticalFlow) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *HilOpticalFlow) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *HilOpticalFlow) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type HilStateQuaternion struct {
	TIME_USEC           uint64
	ATTITUDE_QUATERNION [4]float32
	ROLLSPEED           float32
	PITCHSPEED          float32
	YAWSPEED            float32
	LAT                 int32
	LON                 int32
	ALT                 int32
	VX                  int16
	VY                  int16
	VZ                  int16
	IND_AIRSPEED        uint16
	TRUE_AIRSPEED       uint16
	XACC                int16
	YACC                int16
	ZACC                int16
}

func NewHilStateQuaternion(TIME_USEC uint64, ATTITUDE_QUATERNION [4]float32, ROLLSPEED float32, PITCHSPEED float32, YAWSPEED float32, LAT int32, LON int32, ALT int32, VX int16, VY int16, VZ int16, IND_AIRSPEED uint16, TRUE_AIRSPEED uint16, XACC int16, YACC int16, ZACC int16) *HilStateQuaternion {
	_ = "STUB: not implemented"
	return nil
}

func (*HilStateQuaternion) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*HilStateQuaternion) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*HilStateQuaternion) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *HilStateQuaternion) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *HilStateQuaternion) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_HIL_STATE_QUATERNION_FIELD_attitude_quaternion_LEN = 4
)

type ScaledImu2 struct {
	TIME_BOOT_MS uint32
	XACC         int16
	YACC         int16
	ZACC         int16
	XGYRO        int16
	YGYRO        int16
	ZGYRO        int16
	XMAG         int16
	YMAG         int16
	ZMAG         int16
}

func NewScaledImu2(TIME_BOOT_MS uint32, XACC int16, YACC int16, ZACC int16, XGYRO int16, YGYRO int16, ZGYRO int16, XMAG int16, YMAG int16, ZMAG int16) *ScaledImu2 {
	_ = "STUB: not implemented"
	return nil
}

func (*ScaledImu2) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ScaledImu2) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*ScaledImu2) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *ScaledImu2) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *ScaledImu2) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type LogRequestList struct {
	START            uint16
	END              uint16
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
}

func NewLogRequestList(START uint16, END uint16, TARGET_SYSTEM uint8, TARGET_COMPONENT uint8) *LogRequestList {
	_ = "STUB: not implemented"
	return nil
}

func (*LogRequestList) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*LogRequestList) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*LogRequestList) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *LogRequestList) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *LogRequestList) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type LogEntry struct {
	TIME_UTC     uint32
	SIZE         uint32
	ID           uint16
	NUM_LOGS     uint16
	LAST_LOG_NUM uint16
}

func NewLogEntry(TIME_UTC uint32, SIZE uint32, ID uint16, NUM_LOGS uint16, LAST_LOG_NUM uint16) *LogEntry {
	_ = "STUB: not implemented"
	return nil
}

func (*LogEntry) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*LogEntry) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*LogEntry) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *LogEntry) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *LogEntry) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type LogRequestData struct {
	OFS              uint32
	COUNT            uint32
	ID               uint16
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
}

func NewLogRequestData(OFS uint32, COUNT uint32, ID uint16, TARGET_SYSTEM uint8, TARGET_COMPONENT uint8) *LogRequestData {
	_ = "STUB: not implemented"
	return nil
}

func (*LogRequestData) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*LogRequestData) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*LogRequestData) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *LogRequestData) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *LogRequestData) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type LogData struct {
	OFS   uint32
	ID    uint16
	COUNT uint8
	DATA  [90]uint8
}

func NewLogData(OFS uint32, ID uint16, COUNT uint8, DATA [90]uint8) *LogData {
	_ = "STUB: not implemented"
	return nil
}

func (*LogData) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*LogData) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*LogData) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *LogData) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *LogData) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_LOG_DATA_FIELD_data_LEN = 90
)

type LogErase struct {
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
}

func NewLogErase(TARGET_SYSTEM uint8, TARGET_COMPONENT uint8) *LogErase {
	_ = "STUB: not implemented"
	return nil
}

func (*LogErase) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*LogErase) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*LogErase) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *LogErase) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *LogErase) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type LogRequestEnd struct {
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
}

func NewLogRequestEnd(TARGET_SYSTEM uint8, TARGET_COMPONENT uint8) *LogRequestEnd {
	_ = "STUB: not implemented"
	return nil
}

func (*LogRequestEnd) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*LogRequestEnd) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*LogRequestEnd) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *LogRequestEnd) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *LogRequestEnd) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type GpsInjectData struct {
	TARGET_SYSTEM    uint8
	TARGET_COMPONENT uint8
	LEN              uint8
	DATA             [110]uint8
}

func NewGpsInjectData(TARGET_SYSTEM uint8, TARGET_COMPONENT uint8, LEN uint8, DATA [110]uint8) *GpsInjectData {
	_ = "STUB: not implemented"
	return nil
}

func (*GpsInjectData) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*GpsInjectData) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*GpsInjectData) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *GpsInjectData) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *GpsInjectData) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_GPS_INJECT_DATA_FIELD_data_LEN = 110
)

type Gps2Raw struct {
	TIME_USEC          uint64
	LAT                int32
	LON                int32
	ALT                int32
	DGPS_AGE           uint32
	EPH                uint16
	EPV                uint16
	VEL                uint16
	COG                uint16
	FIX_TYPE           uint8
	SATELLITES_VISIBLE uint8
	DGPS_NUMCH         uint8
}

func NewGps2Raw(TIME_USEC uint64, LAT int32, LON int32, ALT int32, DGPS_AGE uint32, EPH uint16, EPV uint16, VEL uint16, COG uint16, FIX_TYPE uint8, SATELLITES_VISIBLE uint8, DGPS_NUMCH uint8) *Gps2Raw {
	_ = "STUB: not implemented"
	return nil
}

func (*Gps2Raw) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*Gps2Raw) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*Gps2Raw) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *Gps2Raw) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *Gps2Raw) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type PowerStatus struct {
	VCC    uint16
	VSERVO uint16
	FLAGS  uint16
}

func NewPowerStatus(VCC uint16, VSERVO uint16, FLAGS uint16) *PowerStatus {
	_ = "STUB: not implemented"
	return nil
}

func (*PowerStatus) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*PowerStatus) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*PowerStatus) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *PowerStatus) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *PowerStatus) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type SerialControl struct {
	BAUDRATE uint32
	TIMEOUT  uint16
	DEVICE   uint8
	FLAGS    uint8
	COUNT    uint8
	DATA     [70]uint8
}

func NewSerialControl(BAUDRATE uint32, TIMEOUT uint16, DEVICE uint8, FLAGS uint8, COUNT uint8, DATA [70]uint8) *SerialControl {
	_ = "STUB: not implemented"
	return nil
}

func (*SerialControl) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SerialControl) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*SerialControl) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *SerialControl) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *SerialControl) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_SERIAL_CONTROL_FIELD_data_LEN = 70
)

type GpsRtk struct {
	TIME_LAST_BASELINE_MS uint32
	TOW                   uint32
	BASELINE_A_MM         int32
	BASELINE_B_MM         int32
	BASELINE_C_MM         int32
	ACCURACY              uint32
	IAR_NUM_HYPOTHESES    int32
	WN                    uint16
	RTK_RECEIVER_ID       uint8
	RTK_HEALTH            uint8
	RTK_RATE              uint8
	NSATS                 uint8
	BASELINE_COORDS_TYPE  uint8
}

func NewGpsRtk(TIME_LAST_BASELINE_MS uint32, TOW uint32, BASELINE_A_MM int32, BASELINE_B_MM int32, BASELINE_C_MM int32, ACCURACY uint32, IAR_NUM_HYPOTHESES int32, WN uint16, RTK_RECEIVER_ID uint8, RTK_HEALTH uint8, RTK_RATE uint8, NSATS uint8, BASELINE_COORDS_TYPE uint8) *GpsRtk {
	_ = "STUB: not implemented"
	return nil
}

func (*GpsRtk) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*GpsRtk) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*GpsRtk) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *GpsRtk) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *GpsRtk) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type Gps2Rtk struct {
	TIME_LAST_BASELINE_MS uint32
	TOW                   uint32
	BASELINE_A_MM         int32
	BASELINE_B_MM         int32
	BASELINE_C_MM         int32
	ACCURACY              uint32
	IAR_NUM_HYPOTHESES    int32
	WN                    uint16
	RTK_RECEIVER_ID       uint8
	RTK_HEALTH            uint8
	RTK_RATE              uint8
	NSATS                 uint8
	BASELINE_COORDS_TYPE  uint8
}

func NewGps2Rtk(TIME_LAST_BASELINE_MS uint32, TOW uint32, BASELINE_A_MM int32, BASELINE_B_MM int32, BASELINE_C_MM int32, ACCURACY uint32, IAR_NUM_HYPOTHESES int32, WN uint16, RTK_RECEIVER_ID uint8, RTK_HEALTH uint8, RTK_RATE uint8, NSATS uint8, BASELINE_COORDS_TYPE uint8) *Gps2Rtk {
	_ = "STUB: not implemented"
	return nil
}

func (*Gps2Rtk) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*Gps2Rtk) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*Gps2Rtk) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *Gps2Rtk) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *Gps2Rtk) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type DataTransmissionHandshake struct {
	SIZE        uint32
	WIDTH       uint16
	HEIGHT      uint16
	PACKETS     uint16
	TYPE        uint8
	PAYLOAD     uint8
	JPG_QUALITY uint8
}

func NewDataTransmissionHandshake(SIZE uint32, WIDTH uint16, HEIGHT uint16, PACKETS uint16, TYPE uint8, PAYLOAD uint8, JPG_QUALITY uint8) *DataTransmissionHandshake {
	_ = "STUB: not implemented"
	return nil
}

func (*DataTransmissionHandshake) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*DataTransmissionHandshake) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*DataTransmissionHandshake) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *DataTransmissionHandshake) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *DataTransmissionHandshake) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type EncapsulatedData struct {
	SEQNR uint16
	DATA  [253]uint8
}

func NewEncapsulatedData(SEQNR uint16, DATA [253]uint8) *EncapsulatedData {
	_ = "STUB: not implemented"
	return nil
}

func (*EncapsulatedData) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*EncapsulatedData) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*EncapsulatedData) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *EncapsulatedData) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *EncapsulatedData) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_ENCAPSULATED_DATA_FIELD_data_LEN = 253
)

type DistanceSensor struct {
	TIME_BOOT_MS     uint32
	MIN_DISTANCE     uint16
	MAX_DISTANCE     uint16
	CURRENT_DISTANCE uint16
	TYPE             uint8
	ID               uint8
	ORIENTATION      uint8
	COVARIANCE       uint8
}

func NewDistanceSensor(TIME_BOOT_MS uint32, MIN_DISTANCE uint16, MAX_DISTANCE uint16, CURRENT_DISTANCE uint16, TYPE uint8, ID uint8, ORIENTATION uint8, COVARIANCE uint8) *DistanceSensor {
	_ = "STUB: not implemented"
	return nil
}

func (*DistanceSensor) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*DistanceSensor) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*DistanceSensor) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *DistanceSensor) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *DistanceSensor) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type TerrainRequest struct {
	MASK         uint64
	LAT          int32
	LON          int32
	GRID_SPACING uint16
}

func NewTerrainRequest(MASK uint64, LAT int32, LON int32, GRID_SPACING uint16) *TerrainRequest {
	_ = "STUB: not implemented"
	return nil
}

func (*TerrainRequest) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*TerrainRequest) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*TerrainRequest) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *TerrainRequest) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *TerrainRequest) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type TerrainData struct {
	LAT          int32
	LON          int32
	GRID_SPACING uint16
	DATA         [16]int16
	GRIDBIT      uint8
}

func NewTerrainData(LAT int32, LON int32, GRID_SPACING uint16, DATA [16]int16, GRIDBIT uint8) *TerrainData {
	_ = "STUB: not implemented"
	return nil
}

func (*TerrainData) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*TerrainData) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*TerrainData) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *TerrainData) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *TerrainData) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_TERRAIN_DATA_FIELD_data_LEN = 16
)

type TerrainCheck struct {
	LAT int32
	LON int32
}

func NewTerrainCheck(LAT int32, LON int32) *TerrainCheck { _ = "STUB: not implemented"; return nil }

func (*TerrainCheck) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*TerrainCheck) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*TerrainCheck) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *TerrainCheck) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *TerrainCheck) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type TerrainReport struct {
	LAT            int32
	LON            int32
	TERRAIN_HEIGHT float32
	CURRENT_HEIGHT float32
	SPACING        uint16
	PENDING        uint16
	LOADED         uint16
}

func NewTerrainReport(LAT int32, LON int32, TERRAIN_HEIGHT float32, CURRENT_HEIGHT float32, SPACING uint16, PENDING uint16, LOADED uint16) *TerrainReport {
	_ = "STUB: not implemented"
	return nil
}

func (*TerrainReport) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*TerrainReport) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*TerrainReport) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *TerrainReport) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *TerrainReport) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type BatteryStatus struct {
	CURRENT_CONSUMED  int32
	ENERGY_CONSUMED   int32
	VOLTAGE_CELL_1    uint16
	VOLTAGE_CELL_2    uint16
	VOLTAGE_CELL_3    uint16
	VOLTAGE_CELL_4    uint16
	VOLTAGE_CELL_5    uint16
	VOLTAGE_CELL_6    uint16
	CURRENT_BATTERY   int16
	ACCU_ID           uint8
	BATTERY_REMAINING int8
}

func NewBatteryStatus(CURRENT_CONSUMED int32, ENERGY_CONSUMED int32, VOLTAGE_CELL_1 uint16, VOLTAGE_CELL_2 uint16, VOLTAGE_CELL_3 uint16, VOLTAGE_CELL_4 uint16, VOLTAGE_CELL_5 uint16, VOLTAGE_CELL_6 uint16, CURRENT_BATTERY int16, ACCU_ID uint8, BATTERY_REMAINING int8) *BatteryStatus {
	_ = "STUB: not implemented"
	return nil
}

func (*BatteryStatus) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*BatteryStatus) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*BatteryStatus) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *BatteryStatus) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *BatteryStatus) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type Setpoint8Dof struct {
	VAL1          float32
	VAL2          float32
	VAL3          float32
	VAL4          float32
	VAL5          float32
	VAL6          float32
	VAL7          float32
	VAL8          float32
	TARGET_SYSTEM uint8
}

func NewSetpoint8Dof(VAL1 float32, VAL2 float32, VAL3 float32, VAL4 float32, VAL5 float32, VAL6 float32, VAL7 float32, VAL8 float32, TARGET_SYSTEM uint8) *Setpoint8Dof {
	_ = "STUB: not implemented"
	return nil
}

func (*Setpoint8Dof) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*Setpoint8Dof) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*Setpoint8Dof) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *Setpoint8Dof) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *Setpoint8Dof) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type Setpoint6Dof struct {
	TRANS_X       float32
	TRANS_Y       float32
	TRANS_Z       float32
	ROT_X         float32
	ROT_Y         float32
	ROT_Z         float32
	TARGET_SYSTEM uint8
}

func NewSetpoint6Dof(TRANS_X float32, TRANS_Y float32, TRANS_Z float32, ROT_X float32, ROT_Y float32, ROT_Z float32, TARGET_SYSTEM uint8) *Setpoint6Dof {
	_ = "STUB: not implemented"
	return nil
}

func (*Setpoint6Dof) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*Setpoint6Dof) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*Setpoint6Dof) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *Setpoint6Dof) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *Setpoint6Dof) Decode(buf []byte) { _ = "STUB: not implemented"; return }

type MemoryVect struct {
	ADDRESS uint16
	VER     uint8
	TYPE    uint8
	VALUE   [32]int8
}

func NewMemoryVect(ADDRESS uint16, VER uint8, TYPE uint8, VALUE [32]int8) *MemoryVect {
	_ = "STUB: not implemented"
	return nil
}

func (*MemoryVect) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MemoryVect) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*MemoryVect) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *MemoryVect) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *MemoryVect) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_MEMORY_VECT_FIELD_value_LEN = 32
)

type DebugVect struct {
	TIME_USEC uint64
	X         float32
	Y         float32
	Z         float32
	NAME      [10]uint8
}

func NewDebugVect(TIME_USEC uint64, X float32, Y float32, Z float32, NAME [10]uint8) *DebugVect {
	_ = "STUB: not implemented"
	return nil
}

func (*DebugVect) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*DebugVect) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*DebugVect) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *DebugVect) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *DebugVect) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_DEBUG_VECT_FIELD_name_LEN = 10
)

type NamedValueFloat struct {
	TIME_BOOT_MS uint32
	VALUE        float32
	NAME         [10]uint8
}

func NewNamedValueFloat(TIME_BOOT_MS uint32, VALUE float32, NAME [10]uint8) *NamedValueFloat {
	_ = "STUB: not implemented"
	return nil
}

func (*NamedValueFloat) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*NamedValueFloat) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*NamedValueFloat) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *NamedValueFloat) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *NamedValueFloat) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_NAMED_VALUE_FLOAT_FIELD_name_LEN = 10
)

type NamedValueInt struct {
	TIME_BOOT_MS uint32
	VALUE        int32
	NAME         [10]uint8
}

func NewNamedValueInt(TIME_BOOT_MS uint32, VALUE int32, NAME [10]uint8) *NamedValueInt {
	_ = "STUB: not implemented"
	return nil
}

func (*NamedValueInt) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*NamedValueInt) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*NamedValueInt) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *NamedValueInt) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *NamedValueInt) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_NAMED_VALUE_INT_FIELD_name_LEN = 10
)

type Statustext struct {
	SEVERITY uint8
	TEXT     [50]uint8
}

func NewStatustext(SEVERITY uint8, TEXT [50]uint8) *Statustext {
	_ = "STUB: not implemented"
	return nil
}

func (*Statustext) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*Statustext) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*Statustext) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *Statustext) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *Statustext) Decode(buf []byte) { _ = "STUB: not implemented"; return }

const (
	MAVLINK_MSG_STATUSTEXT_FIELD_text_LEN = 50
)

type Debug struct {
	TIME_BOOT_MS uint32
	VALUE        float32
	IND          uint8
}

func NewDebug(TIME_BOOT_MS uint32, VALUE float32, IND uint8) *Debug {
	_ = "STUB: not implemented"
	return nil
}

func (*Debug) Id() uint8 { _ = "STUB: not implemented"; return 0 }

func (*Debug) Len() uint8 { _ = "STUB: not implemented"; return 0 }

func (*Debug) Crc() uint8 { _ = "STUB: not implemented"; return 0 }

func (m *Debug) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *Debug) Decode(buf []byte) { _ = "STUB: not implemented"; return }
