package orangepi5pro

import "gobot.io/x/gobot/v2/platforms/adaptors"

var gpioPinDefinitions = adaptors.DigitalPinDefinitions{
	"8":  {Sysfs: 13, Cdev: adaptors.CdevPin{Chip: 0, Line: 13}},
	"10": {Sysfs: 14, Cdev: adaptors.CdevPin{Chip: 0, Line: 14}},
	"18": {Sysfs: 32, Cdev: adaptors.CdevPin{Chip: 1, Line: 0}},
	"16": {Sysfs: 33, Cdev: adaptors.CdevPin{Chip: 1, Line: 1}},
	"27": {Sysfs: 34, Cdev: adaptors.CdevPin{Chip: 1, Line: 2}},
	"28": {Sysfs: 35, Cdev: adaptors.CdevPin{Chip: 1, Line: 3}},
	"29": {Sysfs: 36, Cdev: adaptors.CdevPin{Chip: 1, Line: 4}},
	"31": {Sysfs: 38, Cdev: adaptors.CdevPin{Chip: 1, Line: 6}},
	"12": {Sysfs: 39, Cdev: adaptors.CdevPin{Chip: 1, Line: 7}},
	"22": {Sysfs: 40, Cdev: adaptors.CdevPin{Chip: 1, Line: 8}},
	"21": {Sysfs: 41, Cdev: adaptors.CdevPin{Chip: 1, Line: 9}},
	"19": {Sysfs: 42, Cdev: adaptors.CdevPin{Chip: 1, Line: 10}},
	"23": {Sysfs: 43, Cdev: adaptors.CdevPin{Chip: 1, Line: 11}},
	"24": {Sysfs: 44, Cdev: adaptors.CdevPin{Chip: 1, Line: 12}},
	"26": {Sysfs: 45, Cdev: adaptors.CdevPin{Chip: 1, Line: 13}},
	"15": {Sysfs: 46, Cdev: adaptors.CdevPin{Chip: 1, Line: 14}},
	"7":  {Sysfs: 47, Cdev: adaptors.CdevPin{Chip: 1, Line: 15}},
	"5":  {Sysfs: 58, Cdev: adaptors.CdevPin{Chip: 1, Line: 26}},
	"3":  {Sysfs: 59, Cdev: adaptors.CdevPin{Chip: 1, Line: 27}},
	"32": {Sysfs: 62, Cdev: adaptors.CdevPin{Chip: 1, Line: 30}},
	"33": {Sysfs: 63, Cdev: adaptors.CdevPin{Chip: 1, Line: 31}},
	"36": {Sysfs: 131, Cdev: adaptors.CdevPin{Chip: 4, Line: 3}},
	"38": {Sysfs: 132, Cdev: adaptors.CdevPin{Chip: 4, Line: 4}},
	"40": {Sysfs: 133, Cdev: adaptors.CdevPin{Chip: 4, Line: 5}},
	"37": {Sysfs: 134, Cdev: adaptors.CdevPin{Chip: 4, Line: 6}},
	"35": {Sysfs: 135, Cdev: adaptors.CdevPin{Chip: 4, Line: 7}},
	"11": {Sysfs: 138, Cdev: adaptors.CdevPin{Chip: 4, Line: 10}},
	"13": {Sysfs: 139, Cdev: adaptors.CdevPin{Chip: 4, Line: 11}},
}

var pwmPinDefinitions = adaptors.PWMPinDefinitions{

	"27": {Dir: "/sys/devices/platform/fd8b0000.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4|5|6|7]$", Channel: 0},

	"28": {Dir: "/sys/devices/platform/fd8b0010.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4|5|6|7]$", Channel: 0},

	"12": {Dir: "/sys/devices/platform/fd8b0030.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4|5|6|7]$", Channel: 0},

	"7": {Dir: "/sys/devices/platform/febf0010.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4|5|6|7]$", Channel: 0},

	"11": {Dir: "/sys/devices/platform/febf0020.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4|5|6|7]$", Channel: 0},

	"32": {Dir: "/sys/devices/platform/febf0020.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4|5|6|7]$", Channel: 0},

	"13": {Dir: "/sys/devices/platform/febf0030.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4|5|6|7]$", Channel: 0},

	"33": {Dir: "/sys/devices/platform/febf0030.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4|5|6|7]$", Channel: 0},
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
