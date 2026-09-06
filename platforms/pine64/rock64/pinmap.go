package rock64

import "gobot.io/x/gobot/v2/platforms/adaptors"

var gpioPinDefinitions = adaptors.DigitalPinDefinitions{
	"13":     {Sysfs: 0, Cdev: adaptors.CdevPin{Chip: 0, Line: 0}},
	"P5_13":  {Sysfs: 27, Cdev: adaptors.CdevPin{Chip: 0, Line: 27}},
	"33_SD":  {Sysfs: 32, Cdev: adaptors.CdevPin{Chip: 1, Line: 0}},
	"35_SD":  {Sysfs: 33, Cdev: adaptors.CdevPin{Chip: 1, Line: 1}},
	"37_SD":  {Sysfs: 34, Cdev: adaptors.CdevPin{Chip: 1, Line: 2}},
	"40_SD":  {Sysfs: 35, Cdev: adaptors.CdevPin{Chip: 1, Line: 3}},
	"38_SD":  {Sysfs: 36, Cdev: adaptors.CdevPin{Chip: 1, Line: 4}},
	"36_SD":  {Sysfs: 37, Cdev: adaptors.CdevPin{Chip: 1, Line: 5}},
	"32_SD":  {Sysfs: 38, Cdev: adaptors.CdevPin{Chip: 1, Line: 6}},
	"7":      {Sysfs: 60, Cdev: adaptors.CdevPin{Chip: 1, Line: 28}},
	"8":      {Sysfs: 64, Cdev: adaptors.CdevPin{Chip: 2, Line: 0}},
	"10":     {Sysfs: 65, Cdev: adaptors.CdevPin{Chip: 2, Line: 1}},
	"12":     {Sysfs: 67, Cdev: adaptors.CdevPin{Chip: 2, Line: 3}},
	"27_SDA": {Sysfs: 68, Cdev: adaptors.CdevPin{Chip: 2, Line: 4}},
	"28_SCL": {Sysfs: 69, Cdev: adaptors.CdevPin{Chip: 2, Line: 5}},
	"26":     {Sysfs: 76, Cdev: adaptors.CdevPin{Chip: 2, Line: 12}},
	"P5_10":  {Sysfs: 79, Cdev: adaptors.CdevPin{Chip: 2, Line: 15}},
	"P5_9":   {Sysfs: 80, Cdev: adaptors.CdevPin{Chip: 2, Line: 16}},
	"P5_3":   {Sysfs: 81, Cdev: adaptors.CdevPin{Chip: 2, Line: 17}},
	"P5_4":   {Sysfs: 82, Cdev: adaptors.CdevPin{Chip: 2, Line: 18}},
	"P5_6":   {Sysfs: 83, Cdev: adaptors.CdevPin{Chip: 2, Line: 19}},
	"P5_12":  {Sysfs: 84, Cdev: adaptors.CdevPin{Chip: 2, Line: 20}},
	"P5_11":  {Sysfs: 85, Cdev: adaptors.CdevPin{Chip: 2, Line: 21}},
	"P5_14":  {Sysfs: 86, Cdev: adaptors.CdevPin{Chip: 2, Line: 22}},
	"P5_5":   {Sysfs: 87, Cdev: adaptors.CdevPin{Chip: 2, Line: 23}},
	"5":      {Sysfs: 88, Cdev: adaptors.CdevPin{Chip: 2, Line: 24}},
	"P5_22":  {Sysfs: 88, Cdev: adaptors.CdevPin{Chip: 2, Line: 24}},
	"3":      {Sysfs: 89, Cdev: adaptors.CdevPin{Chip: 2, Line: 25}},
	"P5_21":  {Sysfs: 89, Cdev: adaptors.CdevPin{Chip: 2, Line: 25}},
	"23_M2":  {Sysfs: 96, Cdev: adaptors.CdevPin{Chip: 3, Line: 0}},
	"19_M2":  {Sysfs: 97, Cdev: adaptors.CdevPin{Chip: 3, Line: 1}},
	"21_M2":  {Sysfs: 98, Cdev: adaptors.CdevPin{Chip: 3, Line: 2}},
	"15":     {Sysfs: 100, Cdev: adaptors.CdevPin{Chip: 3, Line: 4}},
	"16":     {Sysfs: 101, Cdev: adaptors.CdevPin{Chip: 3, Line: 5}},
	"18":     {Sysfs: 102, Cdev: adaptors.CdevPin{Chip: 3, Line: 6}},
	"22":     {Sysfs: 103, Cdev: adaptors.CdevPin{Chip: 3, Line: 7}},
	"24_M2":  {Sysfs: 104, Cdev: adaptors.CdevPin{Chip: 3, Line: 8}},
}

var analogPinDefinitions = adaptors.AnalogPinDefinitions{

	"thermal_zone0": {Path: "/sys/class/thermal/thermal_zone0/temp", W: false, ReadBufLen: 7},
}
