package gobot

import (
	"context"
	"sync"
	"time"

	"github.com/gofrs/uuid"
)

type RobotWorkRegistry struct {
	sync.RWMutex

	r map[string]*RobotWork
}

const (
	EveryWorkKind = "every"
	AfterWorkKind = "after"
)

type RobotWork struct {
	id         uuid.UUID
	kind       string
	tickCount  int
	ctx        context.Context //nolint:containedctx // done by intention
	cancelFunc context.CancelFunc
	function   func()
	ticker     *time.Ticker
	duration   time.Duration
}

func (rw *RobotWork) ID() uuid.UUID { _ = "STUB: not implemented"; return *new(uuid.UUID) }

func (rw *RobotWork) CancelFunc() context.CancelFunc {
	_ = "STUB: not implemented"
	return *new(context.CancelFunc)
}

func (rw *RobotWork) CallCancelFunc() { _ = "STUB: not implemented"; return }

func (rw *RobotWork) Ticker() *time.Ticker { _ = "STUB: not implemented"; return nil }

func (rw *RobotWork) TickCount() int { _ = "STUB: not implemented"; return 0 }

func (rw *RobotWork) Duration() time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

func (rw *RobotWork) String() string { _ = "STUB: not implemented"; return "" }

func (r *Robot) WorkRegistry() *RobotWorkRegistry { _ = "STUB: not implemented"; return nil }

func (r *Robot) Every(ctx context.Context, d time.Duration, f func()) *RobotWork {
	_ = "STUB: not implemented"
	return nil
}

func (r *Robot) After(ctx context.Context, d time.Duration, f func()) *RobotWork {
	_ = "STUB: not implemented"
	return nil
}

func (rwr *RobotWorkRegistry) Get(id uuid.UUID) *RobotWork { _ = "STUB: not implemented"; return nil }

func (rwr *RobotWorkRegistry) delete(id uuid.UUID) { _ = "STUB: not implemented"; return }

func (rwr *RobotWorkRegistry) registerAfter(ctx context.Context, d time.Duration, f func()) *RobotWork {
	_ = "STUB: not implemented"
	return nil
}

func (rwr *RobotWorkRegistry) registerEvery(ctx context.Context, d time.Duration, f func()) *RobotWork {
	_ = "STUB: not implemented"
	return nil
}
