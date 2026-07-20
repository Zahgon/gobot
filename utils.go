package gobot

import (
	"time"
)

func Every(t time.Duration, f func()) *time.Ticker { _ = "STUB: not implemented"; return nil }

func After(t time.Duration, f func()) { _ = "STUB: not implemented"; return }

func Rand(maximum int) int { _ = "STUB: not implemented"; return 0 }

func FromScale(input, minimum, maximum float64) float64 { _ = "STUB: not implemented"; return 0 }

func ToScale(input, minimum, maximum float64) float64 { _ = "STUB: not implemented"; return 0 }

func Rescale(input, fromMin, fromMax, toMin, toMax float64) float64 {
	_ = "STUB: not implemented"
	return 0
}

func DefaultName(name string) string { _ = "STUB: not implemented"; return "" }
