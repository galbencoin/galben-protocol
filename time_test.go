// Activation times and clock limits.

package protocol

import (
	"math"
	"testing"
)

func TestWithinClockLimit(t *testing.T) {
	limit := uint64(60)
	if CompiledNetworkMode == TestNetwork {
		limit = 120
	}
	for _, tc := range []struct {
		timestamp, now uint64
		want           bool
	}{
		{0, math.MaxUint64, true},
		{42, 42, true},
		{limit, 0, true},
		{limit + 1, 0, false},
		{math.MaxUint64, math.MaxUint64 - limit, true},
		{math.MaxUint64, math.MaxUint64 - limit - 1, false},
	} {
		if got := WithinClockLimit(tc.timestamp, tc.now); got != tc.want {
			t.Errorf("%+v: got %v", tc, got)
		}
	}
}

func TestActivation(t *testing.T) {
	if _, err := BlockInterval(0).Activation(1); err != ErrInvalidInterval {
		t.Fatal(err)
	}
	for _, step := range []uint64{1, 10, 300, math.MaxUint64/2 + 1, math.MaxUint64} {
		last := math.MaxUint64 / step * step
		for _, ts := range []uint64{0, step - 1, step, last - 1, last, math.MaxUint64} {
			got, err := BlockInterval(step).Activation(ts)
			if ts >= last {
				if err != ErrTimeOverflow || got != 0 {
					t.Errorf("step %d timestamp %d: %d %v", step, ts, got, err)
				}
			} else if err != nil || got <= ts || got-ts > step || got%step != 0 {
				t.Errorf("step %d timestamp %d: %d %v", step, ts, got, err)
			}
		}
		if step <= 300 {
			if got, err := BlockInterval(step).Activation(step + 1); err != nil || got != (1+(step+1)/step)*step {
				t.Errorf("step %d after boundary: %d %v", step, got, err)
			}
		}
	}
}

func TestCheckGenesis(t *testing.T) {
	for _, tc := range []struct {
		interval              BlockInterval
		timestamp, activation uint64
		want                  error
	}{
		{0, 0, 0, ErrInvalidInterval},
		{10, 0, 0, nil},
		{300, 600, 600, nil},
		{10, 11, 11, ErrInvalidGenesisTime},
		{10, 10, 20, ErrInvalidActivation},
	} {
		if err := tc.interval.CheckGenesis(tc.timestamp, tc.activation); err != tc.want {
			t.Errorf("%+v: %v", tc, err)
		}
	}
}

func TestCheckBlock(t *testing.T) {
	const earliest = 300 - MaxFutureTimestamp
	for _, tc := range []struct {
		interval                           BlockInterval
		timestamp, activation, parent, now uint64
		status                             TimeStatus
		err                                error
	}{
		{10, 300, 310, 301, 0, TimeInvalid, ErrBeforeParent},
		{0, 300, 310, 300, 0, TimeInvalid, ErrInvalidInterval},
		{10, 300, 300, 300, 0, TimeInvalid, ErrInvalidActivation},
		{10, math.MaxUint64, 0, 0, 0, TimeInvalid, ErrTimeOverflow},
		{10, 300, 310, 300, earliest - 1, PendingValidation, nil},
		{10, 300, 310, 300, earliest, PendingActivation, nil},
		{10, 300, 310, 300, 309, PendingActivation, nil},
		{10, 300, 310, 300, 310, TimeReady, nil},
		{10, 300, 310, 300, 311, TimeReady, nil},
	} {
		status, err := tc.interval.CheckBlock(tc.timestamp, tc.activation, tc.parent, tc.now)
		if status != tc.status || err != tc.err {
			t.Errorf("%+v: %v %v", tc, status, err)
		}
	}
}
