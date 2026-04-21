package service

import (
	"fmt"
	"strings"
)

type ChainInfo struct {
	Name        string `json:"name"`
	ChainID     string `json:"chain_id"`
	DisplayName string `json:"display_name"`
	NativeToken string `json:"native_token"`
	ExplorerURL string `json:"explorer_url"`
}

var supportedChains = []ChainInfo{
	{
		Name:        "ethereum",
		ChainID:     "1",
		DisplayName: "Ethereum",
		NativeToken: "ETH",
		ExplorerURL: "https://etherscan.io",
	},
	{
		Name:        "polygon",
		ChainID:     "137",
		DisplayName: "Polygon",
		NativeToken: "MATIC",
		ExplorerURL: "https://polygonscan.com",
	},
	{
		Name:        "arbitrum",
		ChainID:     "42161",
		DisplayName: "Arbitrum One",
		NativeToken: "ETH",
		ExplorerURL: "https://arbiscan.io",
	},
	{
		Name:        "optimism",
		ChainID:     "10",
		DisplayName: "Optimism",
		NativeToken: "ETH",
		ExplorerURL: "https://optimistic.etherscan.io",
	},
	{
		Name:        "base",
		ChainID:     "8453",
		DisplayName: "Base",
		NativeToken: "ETH",
		ExplorerURL: "https://basescan.org",
	},
	{
		Name:        "bsc",
		ChainID:     "56",
		DisplayName: "BNB Chain",
		NativeToken: "BNB",
		ExplorerURL: "https://bscscan.com",
	},
	{
		Name:        "avalanche",
		ChainID:     "43114",
		DisplayName: "Avalanche",
		NativeToken: "AVAX",
		ExplorerURL: "https://snowscan.xyz",
	},
	{
		Name:        "fantom",
		ChainID:     "250",
		DisplayName: "Fantom",
		NativeToken: "FTM",
		ExplorerURL: "https://ftmscan.com",
	},
	{
		Name:        "cronos",
		ChainID:     "25",
		DisplayName: "Cronos",
		NativeToken: "CRO",
		ExplorerURL: "https://cronoscan.com",
	},
}

var chainMap map[string]ChainInfo

func init() {
	chainMap = make(map[string]ChainInfo, len(supportedChains))
	for _, c := range supportedChains {
		chainMap[c.Name] = c
	}
}

func GetChainInfo(name string) (ChainInfo, error) {
	info, ok := chainMap[strings.ToLower(name)]
	if !ok {
		return ChainInfo{}, fmt.Errorf("unsupported chain: %s", name)
	}
	return info, nil
}

func GetSupportedChains() []ChainInfo {
	result := make([]ChainInfo, len(supportedChains))
	copy(result, supportedChains)
	return result
}

func DefaultChain() ChainInfo {
	return supportedChains[0]
}
