package nanopct6

import "gobot.io/x/gobot/v2/platforms/adaptors"

var gpioPinDefinitions = adaptors.DigitalPinDefinitions{
	"10":      {Sysfs: 20, Cdev: adaptors.CdevPin{Chip: 0, Line: 20}},
	"8":       {Sysfs: 21, Cdev: adaptors.CdevPin{Chip: 0, Line: 21}},
	"32":      {Sysfs: 22, Cdev: adaptors.CdevPin{Chip: 0, Line: 22}},
	"27":      {Sysfs: 32, Cdev: adaptors.CdevPin{Chip: 1, Line: 0}},
	"28":      {Sysfs: 33, Cdev: adaptors.CdevPin{Chip: 1, Line: 1}},
	"15":      {Sysfs: 39, Cdev: adaptors.CdevPin{Chip: 1, Line: 7}},
	"26":      {Sysfs: 40, Cdev: adaptors.CdevPin{Chip: 1, Line: 8}},
	"21":      {Sysfs: 41, Cdev: adaptors.CdevPin{Chip: 1, Line: 9}},
	"19":      {Sysfs: 42, Cdev: adaptors.CdevPin{Chip: 1, Line: 10}},
	"23":      {Sysfs: 43, Cdev: adaptors.CdevPin{Chip: 1, Line: 11}},
	"24":      {Sysfs: 44, Cdev: adaptors.CdevPin{Chip: 1, Line: 12}},
	"22":      {Sysfs: 45, Cdev: adaptors.CdevPin{Chip: 1, Line: 13}},
	"5":       {Sysfs: 62, Cdev: adaptors.CdevPin{Chip: 1, Line: 30}},
	"3":       {Sysfs: 63, Cdev: adaptors.CdevPin{Chip: 1, Line: 31}},
	"CSI1_11": {Sysfs: 81, Cdev: adaptors.CdevPin{Chip: 2, Line: 17}},
	"CSI1_12": {Sysfs: 82, Cdev: adaptors.CdevPin{Chip: 2, Line: 18}},
	"35":      {Sysfs: 96, Cdev: adaptors.CdevPin{Chip: 3, Line: 0}},
	"38":      {Sysfs: 97, Cdev: adaptors.CdevPin{Chip: 3, Line: 1}},
	"40":      {Sysfs: 98, Cdev: adaptors.CdevPin{Chip: 3, Line: 2}},
	"36":      {Sysfs: 99, Cdev: adaptors.CdevPin{Chip: 3, Line: 3}},
	"37":      {Sysfs: 100, Cdev: adaptors.CdevPin{Chip: 3, Line: 4}},
	"DSI0_12": {Sysfs: 102, Cdev: adaptors.CdevPin{Chip: 3, Line: 6}},
	"33":      {Sysfs: 104, Cdev: adaptors.CdevPin{Chip: 3, Line: 8}},
	"DSI0_10": {Sysfs: 105, Cdev: adaptors.CdevPin{Chip: 3, Line: 9}},
	"7":       {Sysfs: 106, Cdev: adaptors.CdevPin{Chip: 3, Line: 10}},
	"16":      {Sysfs: 107, Cdev: adaptors.CdevPin{Chip: 3, Line: 11}},
	"18":      {Sysfs: 108, Cdev: adaptors.CdevPin{Chip: 3, Line: 12}},
	"29":      {Sysfs: 109, Cdev: adaptors.CdevPin{Chip: 3, Line: 13}},
	"31":      {Sysfs: 110, Cdev: adaptors.CdevPin{Chip: 3, Line: 14}},
	"12":      {Sysfs: 111, Cdev: adaptors.CdevPin{Chip: 3, Line: 15}},
	"DSI0_8":  {Sysfs: 112, Cdev: adaptors.CdevPin{Chip: 3, Line: 16}},
	"DSI0_14": {Sysfs: 113, Cdev: adaptors.CdevPin{Chip: 3, Line: 17}},
	"11":      {Sysfs: 114, Cdev: adaptors.CdevPin{Chip: 3, Line: 18}},
	"13":      {Sysfs: 115, Cdev: adaptors.CdevPin{Chip: 3, Line: 19}},
	"DSI1_10": {Sysfs: 125, Cdev: adaptors.CdevPin{Chip: 3, Line: 29}},
	"DSI1_8":  {Sysfs: 128, Cdev: adaptors.CdevPin{Chip: 4, Line: 0}},
	"DSI1_14": {Sysfs: 129, Cdev: adaptors.CdevPin{Chip: 4, Line: 1}},
	"DSI1_12": {Sysfs: 131, Cdev: adaptors.CdevPin{Chip: 4, Line: 3}},
	"CSI0_11": {Sysfs: 148, Cdev: adaptors.CdevPin{Chip: 4, Line: 20}},
	"CSI0_12": {Sysfs: 149, Cdev: adaptors.CdevPin{Chip: 4, Line: 21}},
}

var pwmPinDefinitions = adaptors.PWMPinDefinitions{

	"DSI0_10": {Dir: "/sys/devices/platform/fd8b0020.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4|5|6|7]$", Channel: 0},

	"8": {Dir: "/sys/devices/platform/febd0000.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4|5|6|7]$", Channel: 0},

	"32": {Dir: "/sys/devices/platform/febd0010.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4|5|6|7]$", Channel: 0},

	"33": {Dir: "/sys/devices/platform/febe0010.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4|5|6|7]$", Channel: 0},

	"35": {Dir: "/sys/devices/platform/febe0020.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4|5|6|7]$", Channel: 0},

	"DSI1_10": {Dir: "/sys/devices/platform/febe0030.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4|5|6|7]$", Channel: 0},

	"29": {Dir: "/sys/devices/platform/febf0000.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4|5|6|7]$", Channel: 0},

	"31": {Dir: "/sys/devices/platform/febf0010.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4|5|6|7]$", Channel: 0},

	"11": {Dir: "/sys/devices/platform/febf0020.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4|5|6|7]$", Channel: 0},

	"13": {Dir: "/sys/devices/platform/febf0030.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4|5|6|7]$", Channel: 0},
}

var analogPinDefinitions = adaptors.AnalogPinDefinitions{

	"soc_thermal":        {Path: "/sys/class/thermal/thermal_zone0/temp", W: false, ReadBufLen: 7},
	"bigcore0_thermal":   {Path: "/sys/class/thermal/thermal_zone1/temp", W: false, ReadBufLen: 7},
	"bigcore1_thermal":   {Path: "/sys/class/thermal/thermal_zone2/temp", W: false, ReadBufLen: 7},
	"littlecore_thermal": {Path: "/sys/class/thermal/thermal_zone3/temp", W: false, ReadBufLen: 7},
	"center_thermal":     {Path: "/sys/class/thermal/thermal_zone4/temp", W: false, ReadBufLen: 7},
	"gpu_thermal":        {Path: "/sys/class/thermal/thermal_zone5/temp", W: false, ReadBufLen: 7},
	"npu_thermal":        {Path: "/sys/class/thermal/thermal_zone6/temp", W: false, ReadBufLen: 7},
}
