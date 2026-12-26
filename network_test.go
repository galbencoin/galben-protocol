package protocol

import (
	"testing"

	"galben.org/node/internal/poas/pow"
)

func TestNetworkConfig(t *testing.T) {
	id := [ChainIDSize]byte{1}
	hash := [pow.HashSize]byte{2}
	test, testErr := NewTestNetwork(id, hash)
	params := Consensus{BaseDifficulty: 5000, DifficultyGrowthInterval: 100}
	prod, prodErr := NewProductionNetwork(id, hash, params)
	if CompiledNetworkMode == TestNetwork {
		if testErr != nil || test.Mode != TestNetwork || test.Consensus.BaseDifficulty != pow.BaseDifficulty || test.Consensus.DifficultyGrowthInterval != pow.DifficultyGrowthInterval || prodErr == nil {
			t.Fatal(test, testErr, prodErr)
		}
	} else if prodErr != nil || prod.Mode != ProductionNetwork || prod.Consensus != params || prod.ChainID != id || prod.GenesisBlockHash != hash || testErr == nil {
		t.Fatal(prod, prodErr, testErr)
	}
	cfg := NetworkConfig{Mode: CompiledNetworkMode, ChainID: id, GenesisBlockHash: hash, Consensus: params}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []NetworkConfig{
		{Mode: CompiledNetworkMode, GenesisBlockHash: hash, Consensus: params},
		{Mode: CompiledNetworkMode, ChainID: id, Consensus: params},
		{Mode: CompiledNetworkMode, ChainID: id, GenesisBlockHash: hash},
	} {
		if invalid.Validate() == nil {
			t.Fatal("invalid config accepted", invalid)
		}
	}
	if _, err := NewProductionNetwork(id, hash, Consensus{}); err == nil {
		t.Fatal("missing calibration")
	}
	if _, err := NewProductionNetwork(id, hash, Consensus{BaseDifficulty: 1, DifficultyGrowthInterval: 1}); err == nil {
		t.Fatal("invalid base difficulty")
	}
	if _, err := NewProductionNetwork(id, hash, Consensus{BaseDifficulty: 2}); err == nil {
		t.Fatal("zero growth interval")
	}
	if _, err := NewTestNetwork([ChainIDSize]byte{}, hash); err == nil {
		t.Fatal("missing chain ID")
	}
	if _, err := NewTestNetwork(id, [pow.HashSize]byte{}); err == nil {
		t.Fatal("missing genesis hash")
	}
	if err := (NetworkConfig{}).Validate(); err == nil {
		t.Fatal("unknown mode")
	}
}
