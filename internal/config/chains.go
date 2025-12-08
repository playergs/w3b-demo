package config

type ChainConfig struct {
	ChainID int64
	RpcUrl  string
}

func GetSupportedChains() map[string]ChainConfig {
	return map[string]ChainConfig{
		"test": {
			ChainID: 1337,
			RpcUrl:  getEnv("TEST_RPC_URL", "http://localhost:8545"),
		},
		"ethclient": {
			ChainID: 1,
			RpcUrl:  getEnv("ETHEREUM_RPC_URL", "http://localhost:8545"),
		},
		"bsc": {
			ChainID: 56,
			RpcUrl:  getEnv("BSC_RPC_URL", "http://localhost:8545"),
		},
		"polygon": {
			ChainID: 137,
			RpcUrl:  getEnv("POLYGON_RPC_URL", "http://localhost:8545"),
		},
	}
}
