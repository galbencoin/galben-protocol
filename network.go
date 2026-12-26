package protocol

import (
	"errors"

	"galben.org/node/internal/poas/pow"
)

type NetworkMode uint8

const (
	TestNetwork NetworkMode = iota + 1
	ProductionNetwork
)

// Consensus holds the parameters calibrated per network. The remaining
// version 1 rules are fixed by their respective protocol packages.
type Consensus = pow.Parameters

// NetworkConfig describes an existing network, after genesis creation.
type NetworkConfig struct {
	Mode             NetworkMode
	ChainID          [ChainIDSize]byte
	GenesisBlockHash [pow.HashSize]byte
	Consensus        Consensus
}

// NewTestNetwork uses the functional testing parameters only.
func NewTestNetwork(id [ChainIDSize]byte, genesis [pow.HashSize]byte) (NetworkConfig, error) {
	return newNetwork(TestNetwork, id, genesis, Consensus{
		BaseDifficulty:           pow.BaseDifficulty,
		DifficultyGrowthInterval: pow.DifficultyGrowthInterval,
	})
}

// NewProductionNetwork requires explicit calibration and has no test fallback.
func NewProductionNetwork(id [ChainIDSize]byte, genesis [pow.HashSize]byte, params Consensus) (NetworkConfig, error) {
	return newNetwork(ProductionNetwork, id, genesis, params)
}

func newNetwork(mode NetworkMode, id [ChainIDSize]byte, genesis [pow.HashSize]byte, params Consensus) (NetworkConfig, error) {
	cfg := NetworkConfig{Mode: mode, ChainID: id, GenesisBlockHash: genesis, Consensus: params}
	if err := cfg.Validate(); err != nil {
		return NetworkConfig{}, err
	}
	return cfg, nil
}

// Validate treats all-zero identifiers as missing configuration.
func (cfg NetworkConfig) Validate() error {
	if cfg.Mode != TestNetwork && cfg.Mode != ProductionNetwork {
		return errors.New("unknown network mode")
	}
	if cfg.Mode != CompiledNetworkMode {
		return errors.New("network mode does not match compiled consensus profile")
	}
	if cfg.ChainID == [ChainIDSize]byte{} {
		return errors.New("missing chain ID")
	}
	if cfg.GenesisBlockHash == [pow.HashSize]byte{} {
		return errors.New("missing genesis block hash")
	}
	if cfg.Consensus.BaseDifficulty <= 1 || cfg.Consensus.DifficultyGrowthInterval == 0 {
		return errors.New("invalid difficulty parameters")
	}
	return nil
}
