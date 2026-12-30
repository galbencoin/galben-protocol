//go:build testnet

// Values compiled into the test profile.

package protocol

import "testing"

func TestCompiledNetworkMode(t *testing.T) {
	if CompiledNetworkMode != TestNetwork {
		t.Fatal("unexpected testnet profile", CompiledNetworkMode)
	}
}
