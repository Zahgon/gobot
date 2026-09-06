package client

import (
	"bytes"
	"sync"
)

type nwFrameGenerator struct {
	seq   map[byte]byte
	hlen  int
	mutex *sync.Mutex
}

func newNetworkFrameGenerator() *nwFrameGenerator { _ = "STUB: not implemented"; return nil }

func (nwg *nwFrameGenerator) generate(cmd *bytes.Buffer, frameType byte, id byte) *bytes.Buffer {
	_ = "STUB: not implemented"
	return nil
}

//nolint:gosec // TODO: fix later
