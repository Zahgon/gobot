package gpio

import (
	"sync"
	"time"

	"gobot.io/x/gobot/v2"
)

const (
	hcsr04SoundSpeed = 343

	hcsr04StartTransmitTimeout time.Duration = 100 * time.Millisecond
	hcsr04ReceiveTimeout       time.Duration = 60 * time.Millisecond
	hcsr04EmitTriggerDuration  time.Duration = 10 * time.Microsecond
	hcsr04MonitorUpdate        time.Duration = 200 * time.Millisecond

	hcsr04PollInputIntervall time.Duration = 10 * time.Microsecond
)

type hcsr04OptionApplier interface {
	apply(cfg *hcsr04Configuration)
}

type hcsr04Configuration struct {
	useEdgePolling bool
}

type hcsr04UseEdgePollingOption bool

type HCSR04Driver struct {
	*driver

	hcsr04Cfg                    *hcsr04Configuration
	triggerPinID                 string
	echoPinID                    string
	measureMutex                 *sync.Mutex
	triggerPin                   gobot.DigitalPinner
	echoPin                      gobot.DigitalPinner
	lastMeasureMicroSec          int64
	distanceMonitorStopChan      chan struct{}
	distanceMonitorStopWaitGroup *sync.WaitGroup
	delayMicroSecChan            chan int64
	pollQuitChan                 chan struct{}
}

func NewHCSR04Driver(a gobot.Adaptor, triggerPinID, echoPinID string, opts ...interface{}) *HCSR04Driver {
	_ = "STUB: not implemented"
	return nil
}

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

func WithHCSR04UseEdgePolling() hcsr04OptionApplier {
	_ = "STUB: not implemented"
	return *new(hcsr04OptionApplier)
}

func (d *HCSR04Driver) MeasureDistance() (float64, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *HCSR04Driver) Distance() float64 { _ = "STUB: not implemented"; return 0 }

func (d *HCSR04Driver) StartDistanceMonitor() error { _ = "STUB: not implemented"; return nil }

func (d *HCSR04Driver) StopDistanceMonitor() error { _ = "STUB: not implemented"; return nil }

func (d *HCSR04Driver) createEventHandler() func(int, time.Duration, string, uint32, uint32) {
	_ = "STUB: not implemented"
	return nil
}

func (d *HCSR04Driver) stopDistanceMonitor() error { _ = "STUB: not implemented"; return nil }

func (d *HCSR04Driver) measureDistance() error { _ = "STUB: not implemented"; return nil }

func (d *HCSR04Driver) emitTrigger() error { _ = "STUB: not implemented"; return nil }

func (o hcsr04UseEdgePollingOption) String() string { _ = "STUB: not implemented"; return "" }

func (o hcsr04UseEdgePollingOption) apply(cfg *hcsr04Configuration) {
	_ = "STUB: not implemented"
	return
}
