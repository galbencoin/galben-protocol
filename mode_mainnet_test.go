//go:build !testnet

// Values compiled into the production profile.

package protocol

import "testing"

func TestCompiledNetworkMode(t *testing.T) {
	if CompiledNetworkMode != ProductionNetwork {
		t.Fatal("unexpected mainnet profile", CompiledNetworkMode)
	}
}
