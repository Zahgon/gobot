package tinkerboard

import "gobot.io/x/gobot/v2/platforms/adaptors"

var gpioPinDefinitions = adaptors.DigitalPinDefinitions{
	"7":  {Sysfs: 17, Cdev: adaptors.CdevPin{Chip: 0, Line: 17}},
	"10": {Sysfs: 160, Cdev: adaptors.CdevPin{Chip: 5, Line: 8}},
	"8":  {Sysfs: 161, Cdev: adaptors.CdevPin{Chip: 5, Line: 9}},
	"16": {Sysfs: 162, Cdev: adaptors.CdevPin{Chip: 5, Line: 10}},
	"18": {Sysfs: 163, Cdev: adaptors.CdevPin{Chip: 5, Line: 11}},
	"11": {Sysfs: 164, Cdev: adaptors.CdevPin{Chip: 5, Line: 12}},
	"29": {Sysfs: 165, Cdev: adaptors.CdevPin{Chip: 5, Line: 13}},
	"13": {Sysfs: 166, Cdev: adaptors.CdevPin{Chip: 5, Line: 14}},
	"15": {Sysfs: 167, Cdev: adaptors.CdevPin{Chip: 5, Line: 15}},
	"31": {Sysfs: 168, Cdev: adaptors.CdevPin{Chip: 5, Line: 16}},
	"22": {Sysfs: 171, Cdev: adaptors.CdevPin{Chip: 5, Line: 19}},
	"12": {Sysfs: 184, Cdev: adaptors.CdevPin{Chip: 6, Line: 0}},
	"35": {Sysfs: 185, Cdev: adaptors.CdevPin{Chip: 6, Line: 1}},
	"38": {Sysfs: 187, Cdev: adaptors.CdevPin{Chip: 6, Line: 3}},
	"40": {Sysfs: 188, Cdev: adaptors.CdevPin{Chip: 6, Line: 4}},
	"36": {Sysfs: 223, Cdev: adaptors.CdevPin{Chip: 7, Line: 7}},
	"37": {Sysfs: 224, Cdev: adaptors.CdevPin{Chip: 7, Line: 8}},
	"27": {Sysfs: 233, Cdev: adaptors.CdevPin{Chip: 7, Line: 17}},
	"28": {Sysfs: 234, Cdev: adaptors.CdevPin{Chip: 7, Line: 18}},
	"33": {Sysfs: 238, Cdev: adaptors.CdevPin{Chip: 7, Line: 22}},
	"32": {Sysfs: 239, Cdev: adaptors.CdevPin{Chip: 7, Line: 23}},
	"26": {Sysfs: 251, Cdev: adaptors.CdevPin{Chip: 8, Line: 3}},
	"3":  {Sysfs: 252, Cdev: adaptors.CdevPin{Chip: 8, Line: 4}},
	"5":  {Sysfs: 253, Cdev: adaptors.CdevPin{Chip: 8, Line: 5}},
	"23": {Sysfs: 254, Cdev: adaptors.CdevPin{Chip: 8, Line: 6}},
	"24": {Sysfs: 255, Cdev: adaptors.CdevPin{Chip: 8, Line: 7}},
	"21": {Sysfs: 256, Cdev: adaptors.CdevPin{Chip: 8, Line: 8}},
	"19": {Sysfs: 257, Cdev: adaptors.CdevPin{Chip: 8, Line: 9}},
}

var pwmPinDefinitions = adaptors.PWMPinDefinitions{

	"33": {Dir: "/sys/devices/platform/ff680020.pwm/pwm/", DirRegexp: "pwmchip[0|1|2]$", Channel: 0},

	"32": {Dir: "/sys/devices/platform/ff680030.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3]$", Channel: 0},
}

var analogPinDefinitions = adaptors.AnalogPinDefinitions{

	"thermal_zone0": {Path: "/sys/class/thermal/thermal_zone0/temp", W: false, ReadBufLen: 7},
	"thermal_zone1": {Path: "/sys/class/thermal/thermal_zone1/temp", W: false, ReadBufLen: 7},
}
