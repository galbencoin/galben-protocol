//go:build testnet

package protocol

import "testing"

func TestCompiledNetworkMode(t *testing.T) {
	if CompiledNetworkMode != TestNetwork {
		t.Fatal("unexpected testnet profile", CompiledNetworkMode)
	}
}
