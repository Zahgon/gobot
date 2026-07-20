package tinkerboard2

import "gobot.io/x/gobot/v2/platforms/adaptors"

var gpioPinDefinitions = adaptors.DigitalPinDefinitions{
	"26":    {Sysfs: 6, Cdev: adaptors.CdevPin{Chip: 0, Line: 6}},
	"7":     {Sysfs: 8, Cdev: adaptors.CdevPin{Chip: 0, Line: 8}},
	"21":    {Sysfs: 39, Cdev: adaptors.CdevPin{Chip: 1, Line: 7}},
	"19":    {Sysfs: 40, Cdev: adaptors.CdevPin{Chip: 1, Line: 8}},
	"23":    {Sysfs: 41, Cdev: adaptors.CdevPin{Chip: 1, Line: 9}},
	"24":    {Sysfs: 42, Cdev: adaptors.CdevPin{Chip: 1, Line: 10}},
	"DSI_1": {Sysfs: 48, Cdev: adaptors.CdevPin{Chip: 1, Line: 20}},
	"DSI_2": {Sysfs: 48, Cdev: adaptors.CdevPin{Chip: 1, Line: 21}},
	"27":    {Sysfs: 71, Cdev: adaptors.CdevPin{Chip: 2, Line: 7}},
	"28":    {Sysfs: 72, Cdev: adaptors.CdevPin{Chip: 2, Line: 8}},
	"3":     {Sysfs: 73, Cdev: adaptors.CdevPin{Chip: 2, Line: 9}},
	"5":     {Sysfs: 74, Cdev: adaptors.CdevPin{Chip: 2, Line: 10}},
	"CSI_3": {Sysfs: 75, Cdev: adaptors.CdevPin{Chip: 2, Line: 11}},
	"10":    {Sysfs: 80, Cdev: adaptors.CdevPin{Chip: 2, Line: 16}},
	"8":     {Sysfs: 81, Cdev: adaptors.CdevPin{Chip: 2, Line: 17}},
	"36":    {Sysfs: 82, Cdev: adaptors.CdevPin{Chip: 2, Line: 18}},
	"11":    {Sysfs: 83, Cdev: adaptors.CdevPin{Chip: 2, Line: 19}},
	"15":    {Sysfs: 84, Cdev: adaptors.CdevPin{Chip: 2, Line: 20}},
	"13":    {Sysfs: 85, Cdev: adaptors.CdevPin{Chip: 2, Line: 21}},
	"16":    {Sysfs: 86, Cdev: adaptors.CdevPin{Chip: 2, Line: 22}},
	"18":    {Sysfs: 87, Cdev: adaptors.CdevPin{Chip: 2, Line: 23}},
	"12":    {Sysfs: 120, Cdev: adaptors.CdevPin{Chip: 3, Line: 24}},
	"35":    {Sysfs: 121, Cdev: adaptors.CdevPin{Chip: 3, Line: 25}},
	"38":    {Sysfs: 123, Cdev: adaptors.CdevPin{Chip: 3, Line: 27}},
	"22":    {Sysfs: 124, Cdev: adaptors.CdevPin{Chip: 3, Line: 28}},
	"31":    {Sysfs: 125, Cdev: adaptors.CdevPin{Chip: 3, Line: 29}},
	"29":    {Sysfs: 126, Cdev: adaptors.CdevPin{Chip: 3, Line: 30}},
	"40":    {Sysfs: 127, Cdev: adaptors.CdevPin{Chip: 3, Line: 31}},
	"CSI_1": {Sysfs: 128, Cdev: adaptors.CdevPin{Chip: 4, Line: 1}},
	"CSI_2": {Sysfs: 129, Cdev: adaptors.CdevPin{Chip: 4, Line: 2}},
	"CSI_4": {Sysfs: 130, Cdev: adaptors.CdevPin{Chip: 4, Line: 3}},
	"32":    {Sysfs: 146, Cdev: adaptors.CdevPin{Chip: 4, Line: 18}},
	"J6_1":  {Sysfs: 147, Cdev: adaptors.CdevPin{Chip: 4, Line: 19}},
	"J6_2":  {Sysfs: 148, Cdev: adaptors.CdevPin{Chip: 4, Line: 20}},
	"37":    {Sysfs: 149, Cdev: adaptors.CdevPin{Chip: 4, Line: 21}},
	"33":    {Sysfs: 150, Cdev: adaptors.CdevPin{Chip: 4, Line: 22}},
}

var pwmPinDefinitions = adaptors.PWMPinDefinitions{

	"32": {Dir: "/sys/devices/platform/ff420000.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3]$", Channel: 0},

	"33": {Dir: "/sys/devices/platform/ff420010.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3]$", Channel: 0},

	"26": {Dir: "/sys/devices/platform/ff420030.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3]$", Channel: 0},
}
