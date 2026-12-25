package protocol

import (
	"testing"

	"galben.org/node/internal/poas/pow"
)

func TestNetworkConfig(t *testing.T) {
	id := [ChainIDSize]byte{1}
	hash := [pow.HashSize]byte{2}
	test, err := NewTestNetwork(id, hash)
	if err != nil || test.Mode != TestNetwork || test.Consensus.BaseDifficulty != pow.BaseDifficulty || test.Consensus.DifficultyGrowthInterval != pow.DifficultyGrowthInterval {
		t.Fatal(test, err)
	}
	params := Consensus{BaseDifficulty: 5000, DifficultyGrowthInterval: 100}
	prod, err := NewProductionNetwork(id, hash, params)
	if err != nil || prod.Mode != ProductionNetwork || prod.Consensus != params || prod.ChainID != id || prod.GenesisBlockHash != hash {
		t.Fatal(prod, err)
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
