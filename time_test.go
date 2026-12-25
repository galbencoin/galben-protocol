package protocol_test

import (
	"math"
	"testing"

	"galben.org/node/internal/block"
	"galben.org/node/internal/protocol"
)

func TestBlockTiming(t *testing.T) {
	const interval protocol.BlockInterval = block.MinimumBlockInterval
	for _, tc := range []struct {
		timestamp, activation, parent, now uint64
		status                             protocol.TimeStatus
		err                                error
	}{
		{299, 300, 0, 300, protocol.TimeReady, nil},
		{300, 600, 300, 239, protocol.PendingValidation, nil},
		{300, 600, 300, 240, protocol.PendingActivation, nil},
		{300, 600, 300, 599, protocol.PendingActivation, nil},
		{300, 600, 300, 600, protocol.TimeReady, nil},
		{300, 600, 300, 2000, protocol.TimeReady, nil},
		{299, 300, 300, 301, protocol.TimeInvalid, protocol.ErrBeforeParent},
		{300, 300, 0, 600, protocol.TimeInvalid, protocol.ErrInvalidActivation},
		{math.MaxUint64, 0, 0, math.MaxUint64, protocol.TimeInvalid, protocol.ErrTimeOverflow},
	} {
		got, err := interval.CheckBlock(tc.timestamp, tc.activation, tc.parent, tc.now)
		if got != tc.status || err != tc.err {
			t.Errorf("%+v: %v %v", tc, got, err)
		}
	}
	if !protocol.WithinClockLimit(math.MaxUint64, math.MaxUint64-1) {
		t.Fatal("clock limit overflow")
	}
	if _, err := protocol.BlockInterval(0).Activation(1); err != protocol.ErrInvalidInterval {
		t.Fatal(err)
	}
	if err := interval.CheckGenesis(300, 300); err != nil {
		t.Fatal(err)
	}
	if err := interval.CheckGenesis(301, 301); err != protocol.ErrInvalidGenesisTime {
		t.Fatal(err)
	}
	if err := interval.CheckGenesis(300, 600); err != protocol.ErrInvalidActivation {
		t.Fatal(err)
	}
	if err := protocol.BlockInterval(0).CheckGenesis(0, 0); err != protocol.ErrInvalidInterval {
		t.Fatal(err)
	}
}
