// Validation of the network configuration and its stored fields.

package protocol

import (
	"bytes"
	"encoding/binary"
	"testing"

	"galben.org/node/internal/poas/pow"
)

func TestNetworkConfig(t *testing.T) {
	id := [ChainIDSize]byte{1}
	hash := [pow.HashSize]byte{2}
	params := Consensus{BaseDifficulty: 5000, DifficultyGrowthInterval: 100}
	test, testErr := NewTestNetwork(id, hash)
	prod, prodErr := NewProductionNetwork(id, hash, params)
	const mismatch = "network mode does not match compiled consensus profile"
	if CompiledNetworkMode == TestNetwork {
		want := NetworkConfig{Mode: TestNetwork, ChainID: id, GenesisBlockHash: hash, Consensus: Consensus{BaseDifficulty: 10, DifficultyGrowthInterval: 105120}}
		if testErr != nil || test != want || prodErr == nil || prodErr.Error() != mismatch {
			t.Fatal(test, testErr, prodErr)
		}
		if _, err := NewTestNetwork([ChainIDSize]byte{}, hash); err == nil || err.Error() != "missing chain ID" {
			t.Fatal(err)
		}
		if _, err := NewTestNetwork(id, [pow.HashSize]byte{}); err == nil || err.Error() != "missing genesis block hash" {
			t.Fatal(err)
		}
	} else {
		want := NetworkConfig{Mode: ProductionNetwork, ChainID: id, GenesisBlockHash: hash, Consensus: params}
		if prodErr != nil || prod != want || testErr == nil || testErr.Error() != mismatch {
			t.Fatal(prod, prodErr, testErr)
		}
		for _, invalid := range []Consensus{{}, {BaseDifficulty: 1, DifficultyGrowthInterval: 1}, {BaseDifficulty: 2}} {
			if _, err := NewProductionNetwork(id, hash, invalid); err == nil || err.Error() != "invalid difficulty parameters" {
				t.Fatal(invalid, err)
			}
		}
	}
}

func TestNetworkValidation(t *testing.T) {
	base := NetworkConfig{
		Mode: CompiledNetworkMode, ChainID: [ChainIDSize]byte{1}, GenesisBlockHash: [pow.HashSize]byte{2},
		Consensus: Consensus{BaseDifficulty: 2, DifficultyGrowthInterval: 1},
	}
	if err := base.Validate(); err != nil {
		t.Fatal(err)
	}
	other := TestNetwork
	rulesError := "experimental block rules require testnet"
	if CompiledNetworkMode == TestNetwork {
		other = ProductionNetwork
		rulesError = ""
	}
	for _, tc := range []struct {
		name   string
		change func(*NetworkConfig)
		want   string
	}{
		{"zero mode", func(c *NetworkConfig) { c.Mode = 0 }, "unknown network mode"},
		{"unknown mode", func(c *NetworkConfig) { c.Mode = 255 }, "unknown network mode"},
		{"other profile", func(c *NetworkConfig) { c.Mode = other }, "network mode does not match compiled consensus profile"},
		{"chain ID", func(c *NetworkConfig) { c.ChainID = [ChainIDSize]byte{} }, "missing chain ID"},
		{"genesis hash", func(c *NetworkConfig) { c.GenesisBlockHash = [pow.HashSize]byte{} }, "missing genesis block hash"},
		{"zero difficulty", func(c *NetworkConfig) { c.Consensus.BaseDifficulty = 0 }, "invalid difficulty parameters"},
		{"unit difficulty", func(c *NetworkConfig) { c.Consensus.BaseDifficulty = 1 }, "invalid difficulty parameters"},
		{"zero interval", func(c *NetworkConfig) { c.Consensus.DifficultyGrowthInterval = 0 }, "invalid difficulty parameters"},
		{"experimental rules", func(c *NetworkConfig) { c.Rules.ASRWindow = 3 }, rulesError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := base
			tc.change(&cfg)
			got := ""
			if err := cfg.Validate(); err != nil {
				got = err.Error()
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestStoredNetworkFields(t *testing.T) {
	// GLB5:2 stores both mode values and the consensus fields in declaration order.
	var buf bytes.Buffer
	params := Consensus{BaseDifficulty: 1000, DifficultyGrowthInterval: 105120}
	for _, field := range []any{TestNetwork, ProductionNetwork, params} {
		if err := binary.Write(&buf, binary.BigEndian, field); err != nil {
			t.Fatal(err)
		}
	}
	want := []byte{1, 2, 0, 0, 0, 0, 0, 0, 3, 0xe8, 0, 0, 0, 0, 0, 1, 0x9a, 0xa0}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("stored fields: %x", buf.Bytes())
	}
}
