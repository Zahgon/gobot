package nanopi

import "gobot.io/x/gobot/v2/platforms/adaptors"

var neoDigitalPinDefinitions = adaptors.DigitalPinDefinitions{
	"11": {Sysfs: 0, Cdev: adaptors.CdevPin{Chip: 0, Line: 0}},
	"22": {Sysfs: 1, Cdev: adaptors.CdevPin{Chip: 0, Line: 1}},
	"13": {Sysfs: 2, Cdev: adaptors.CdevPin{Chip: 0, Line: 2}},
	"15": {Sysfs: 3, Cdev: adaptors.CdevPin{Chip: 0, Line: 3}},
	"12": {Sysfs: 6, Cdev: adaptors.CdevPin{Chip: 0, Line: 6}},
	"19": {Sysfs: 64, Cdev: adaptors.CdevPin{Chip: 0, Line: 64}},
	"21": {Sysfs: 65, Cdev: adaptors.CdevPin{Chip: 0, Line: 65}},
	"23": {Sysfs: 66, Cdev: adaptors.CdevPin{Chip: 0, Line: 66}},
	"24": {Sysfs: 67, Cdev: adaptors.CdevPin{Chip: 0, Line: 67}},
	"8":  {Sysfs: 198, Cdev: adaptors.CdevPin{Chip: 0, Line: 198}},
	"10": {Sysfs: 199, Cdev: adaptors.CdevPin{Chip: 0, Line: 199}},
	"16": {Sysfs: 200, Cdev: adaptors.CdevPin{Chip: 0, Line: 200}},
	"18": {Sysfs: 201, Cdev: adaptors.CdevPin{Chip: 0, Line: 201}},
	"7":  {Sysfs: 203, Cdev: adaptors.CdevPin{Chip: 0, Line: 203}},
}

var neoPWMPinDefinitions = adaptors.PWMPinDefinitions{

	"PWM": {Dir: "/sys/devices/platform/soc/1c21400.pwm/pwm/", DirRegexp: "pwmchip[0]$", Channel: 0},
}

var analogPinDefinitions = adaptors.AnalogPinDefinitions{

	"thermal_zone0": {Path: "/sys/class/thermal/thermal_zone0/temp", W: false, ReadBufLen: 7},
}
