package system

import (
	"time"
)

func startEdgePolling(
	pinLabel string,
	pinReadFunc func() (int, error),
	pollInterval time.Duration,
	wantedEdge int,
	eventHandler func(offset int, t time.Duration, et string, sn uint32, lsn uint32),
	quitChan chan struct{},
) error {
	_ = "STUB: not implemented"
	return nil
}
