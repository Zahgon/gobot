package zero

import "gobot.io/x/gobot/v2/platforms/adaptors"

//nolint:lll // ok here
var gpioPinDefinitions = adaptors.DigitalPinDefinitions{
	"8":   {Sysfs: 412, Cdev: adaptors.CdevPin{Chip: 1, Line: 0}},
	"10":  {Sysfs: 413, Cdev: adaptors.CdevPin{Chip: 1, Line: 1}},
	"11":  {Sysfs: 414, Cdev: adaptors.CdevPin{Chip: 1, Line: 2}},
	"28":  {Sysfs: 414, Cdev: adaptors.CdevPin{Chip: 1, Line: 2}},
	"7":   {Sysfs: 415, Cdev: adaptors.CdevPin{Chip: 1, Line: 3}},
	"27":  {Sysfs: 415, Cdev: adaptors.CdevPin{Chip: 1, Line: 3}},
	"32":  {Sysfs: 416, Cdev: adaptors.CdevPin{Chip: 1, Line: 4}},
	"35":  {Sysfs: 420, Cdev: adaptors.CdevPin{Chip: 1, Line: 8}},
	"37":  {Sysfs: 421, Cdev: adaptors.CdevPin{Chip: 1, Line: 9}},
	"LED": {Sysfs: 422, Cdev: adaptors.CdevPin{Chip: 1, Line: 10}},
	"40":  {Sysfs: 423, Cdev: adaptors.CdevPin{Chip: 1, Line: 11}},
	"19":  {Sysfs: 447, Cdev: adaptors.CdevPin{Chip: 0, Line: 20}},
	"21":  {Sysfs: 448, Cdev: adaptors.CdevPin{Chip: 0, Line: 21}},
	"24":  {Sysfs: 449, Cdev: adaptors.CdevPin{Chip: 0, Line: 22}},
	"23":  {Sysfs: 450, Cdev: adaptors.CdevPin{Chip: 0, Line: 23}},
	"36":  {Sysfs: 451, Cdev: adaptors.CdevPin{Chip: 0, Line: 24}},
	"22":  {Sysfs: 475, Cdev: adaptors.CdevPin{Chip: 0, Line: 48}},
	"3":   {Sysfs: 490, Cdev: adaptors.CdevPin{Chip: 0, Line: 63}},
	"5":   {Sysfs: 491, Cdev: adaptors.CdevPin{Chip: 0, Line: 64}},
	"18":  {Sysfs: 500, Cdev: adaptors.CdevPin{Chip: 0, Line: 73}},
	"12":  {Sysfs: 501, Cdev: adaptors.CdevPin{Chip: 0, Line: 74}},
	"16":  {Sysfs: 502, Cdev: adaptors.CdevPin{Chip: 0, Line: 75}},
	"13":  {Sysfs: 503, Cdev: adaptors.CdevPin{Chip: 0, Line: 76}},
}

var pwmPinDefinitions = adaptors.PWMPinDefinitions{

	"32": {Dir: "/sys/devices/platform/soc/ff800000.bus/ff802000.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4]$", Channel: 0},
	"40": {Dir: "/sys/devices/platform/soc/ff800000.bus/ff807000.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4]$", Channel: 0},
	"18": {Dir: "/sys/devices/platform/soc/ffd00000.bus/ffd1a000.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4]$", Channel: 0},

	"21": {Dir: "/sys/devices/platform/soc/ffd00000.bus/ffd19000.pwm/pwm/", DirRegexp: "pwmchip[0|1|2|3|4]$", Channel: 1},
}

var analogPinDefinitions = adaptors.AnalogPinDefinitions{

	"cpu_thermal": {Path: "/sys/class/thermal/thermal_zone0/temp", W: false, ReadBufLen: 7},
	"ddr_thermal": {Path: "/sys/class/thermal/thermal_zone1/temp", W: false, ReadBufLen: 7},

	"15": {
		Path: "/sys/bus/platform/drivers/meson-saradc/ff809000.adc/iio:device0/in_voltage1_raw", W: false, ReadBufLen: 4,
	},
	"15_mean": {
		Path: "/sys/bus/platform/drivers/meson-saradc/ff809000.adc/iio:device0/in_voltage1_mean_raw", W: false, ReadBufLen: 4,
	},
	"26": {
		Path: "/sys/bus/platform/drivers/meson-saradc/ff809000.adc/iio:device0/in_voltage2_raw", W: false, ReadBufLen: 4,
	},
	"26_mean": {
		Path: "/sys/bus/platform/drivers/meson-saradc/ff809000.adc/iio:device0/in_voltage2_mean_raw", W: false, ReadBufLen: 4,
	},
}
