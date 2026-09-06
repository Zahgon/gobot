package pocketbeagle

import "gobot.io/x/gobot/v2/platforms/adaptors"

var gpioPinDefinitions = adaptors.DigitalPinDefinitions{

	"P1_08": {Sysfs: 2, Cdev: adaptors.CdevPin{Chip: 0, Line: 2}},
	"P1_10": {Sysfs: 3, Cdev: adaptors.CdevPin{Chip: 0, Line: 3}},
	"P1_12": {Sysfs: 4, Cdev: adaptors.CdevPin{Chip: 0, Line: 4}},
	"P1_06": {Sysfs: 5, Cdev: adaptors.CdevPin{Chip: 0, Line: 5}},

	"P2_29": {Sysfs: 7, Cdev: adaptors.CdevPin{Chip: 0, Line: 7}},

	"P1_26": {Sysfs: 12, Cdev: adaptors.CdevPin{Chip: 0, Line: 12}},
	"P1_28": {Sysfs: 13, Cdev: adaptors.CdevPin{Chip: 0, Line: 13}},
	"P2_11": {Sysfs: 14, Cdev: adaptors.CdevPin{Chip: 0, Line: 14}},
	"P2_09": {Sysfs: 15, Cdev: adaptors.CdevPin{Chip: 0, Line: 15}},

	"P2_31": {Sysfs: 19, Cdev: adaptors.CdevPin{Chip: 0, Line: 19}},
	"P1_20": {Sysfs: 20, Cdev: adaptors.CdevPin{Chip: 0, Line: 20}},

	"P2_03": {Sysfs: 23, Cdev: adaptors.CdevPin{Chip: 0, Line: 23}},

	"P1_34": {Sysfs: 26, Cdev: adaptors.CdevPin{Chip: 0, Line: 26}},
	"P2_19": {Sysfs: 27, Cdev: adaptors.CdevPin{Chip: 0, Line: 27}},

	"P2_05": {Sysfs: 30, Cdev: adaptors.CdevPin{Chip: 0, Line: 30}},
	"P2_07": {Sysfs: 31, Cdev: adaptors.CdevPin{Chip: 0, Line: 31}},

	"P2_27": {Sysfs: 40, Cdev: adaptors.CdevPin{Chip: 1, Line: 8}},
	"P2_25": {Sysfs: 41, Cdev: adaptors.CdevPin{Chip: 1, Line: 9}},
	"P1_32": {Sysfs: 42, Cdev: adaptors.CdevPin{Chip: 1, Line: 10}},
	"P1_30": {Sysfs: 43, Cdev: adaptors.CdevPin{Chip: 1, Line: 11}},
	"P2_24": {Sysfs: 44, Cdev: adaptors.CdevPin{Chip: 1, Line: 12}},
	"P2_33": {Sysfs: 45, Cdev: adaptors.CdevPin{Chip: 1, Line: 13}},
	"P2_22": {Sysfs: 46, Cdev: adaptors.CdevPin{Chip: 1, Line: 14}},
	"P2_18": {Sysfs: 47, Cdev: adaptors.CdevPin{Chip: 1, Line: 15}},

	"P2_01": {Sysfs: 50, Cdev: adaptors.CdevPin{Chip: 1, Line: 18}},

	"P2_10": {Sysfs: 52, Cdev: adaptors.CdevPin{Chip: 1, Line: 20}},
	"usr0":  {Sysfs: -1, Cdev: adaptors.CdevPin{Chip: 1, Line: 21}},
	"usr1":  {Sysfs: -1, Cdev: adaptors.CdevPin{Chip: 1, Line: 22}},
	"usr2":  {Sysfs: -1, Cdev: adaptors.CdevPin{Chip: 1, Line: 23}},
	"usr3":  {Sysfs: -1, Cdev: adaptors.CdevPin{Chip: 1, Line: 24}},
	"P2_06": {Sysfs: 57, Cdev: adaptors.CdevPin{Chip: 1, Line: 25}},
	"P2_04": {Sysfs: 58, Cdev: adaptors.CdevPin{Chip: 1, Line: 26}},
	"P2_02": {Sysfs: 59, Cdev: adaptors.CdevPin{Chip: 1, Line: 27}},
	"P2_08": {Sysfs: 60, Cdev: adaptors.CdevPin{Chip: 1, Line: 28}},

	"P2_20": {Sysfs: 64, Cdev: adaptors.CdevPin{Chip: 2, Line: 0}},
	"P2_17": {Sysfs: 65, Cdev: adaptors.CdevPin{Chip: 2, Line: 1}},

	"P2_35": {Sysfs: 86, Cdev: adaptors.CdevPin{Chip: 2, Line: 22}},
	"P1_02": {Sysfs: 87, Cdev: adaptors.CdevPin{Chip: 2, Line: 23}},
	"P1_35": {Sysfs: 88, Cdev: adaptors.CdevPin{Chip: 2, Line: 24}},
	"P1_04": {Sysfs: 89, Cdev: adaptors.CdevPin{Chip: 2, Line: 25}},

	"P1_36": {Sysfs: 110, Cdev: adaptors.CdevPin{Chip: 3, Line: 14}},
	"P1_33": {Sysfs: 111, Cdev: adaptors.CdevPin{Chip: 3, Line: 15}},
	"P2_32": {Sysfs: 112, Cdev: adaptors.CdevPin{Chip: 3, Line: 16}},
	"P2_30": {Sysfs: 113, Cdev: adaptors.CdevPin{Chip: 3, Line: 17}},
	"P1_31": {Sysfs: 114, Cdev: adaptors.CdevPin{Chip: 3, Line: 18}},
	"P2_34": {Sysfs: 115, Cdev: adaptors.CdevPin{Chip: 3, Line: 19}},
	"P2_28": {Sysfs: 116, Cdev: adaptors.CdevPin{Chip: 3, Line: 20}},
	"P1_29": {Sysfs: 117, Cdev: adaptors.CdevPin{Chip: 3, Line: 21}},
}

var pwmPinMap = adaptors.PWMPinDefinitions{
	"P1_33": {Dir: "/sys/devices/platform/ocp/48300000.epwmss/48300200.pwm/pwm/", DirRegexp: "pwmchip[0-9]+$", Channel: 1},
	"P1_36": {Dir: "/sys/devices/platform/ocp/48300000.epwmss/48300200.pwm/pwm/", DirRegexp: "pwmchip[0-9]+$", Channel: 0},

	"P2_1": {Dir: "/sys/devices/platform/ocp/48302000.epwmss/48302200.pwm/pwm/", DirRegexp: "pwmchip[0-9]+$", Channel: 0},
	"P2_3": {Dir: "/sys/devices/platform/ocp/48304000.epwmss/48304200.pwm/pwm/", DirRegexp: "pwmchip[0-9]+$", Channel: 1},
}

var analogPinMap = adaptors.AnalogPinDefinitions{
	"P1_19": {Path: "/sys/bus/iio/devices/iio:device0/in_voltage0_raw", W: false, ReadBufLen: 1024},
	"P1_21": {Path: "/sys/bus/iio/devices/iio:device0/in_voltage1_raw", W: false, ReadBufLen: 1024},
	"P1_23": {Path: "/sys/bus/iio/devices/iio:device0/in_voltage2_raw", W: false, ReadBufLen: 1024},
	"P1_25": {Path: "/sys/bus/iio/devices/iio:device0/in_voltage3_raw", W: false, ReadBufLen: 1024},
	"P1_27": {Path: "/sys/bus/iio/devices/iio:device0/in_voltage4_raw", W: false, ReadBufLen: 1024},
	"P2_36": {Path: "/sys/bus/iio/devices/iio:device0/in_voltage7_raw", W: false, ReadBufLen: 1024},
}
