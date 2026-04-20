package service

import "testing"

func TestGetChainInfo_Ethereum(t *testing.T) {
	info, err := GetChainInfo("ethereum")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ChainID != "1" {
		t.Errorf("expected chainID 1, got %s", info.ChainID)
	}
	if info.NativeToken != "ETH" {
		t.Errorf("expected native token ETH, got %s", info.NativeToken)
	}
}

func TestGetChainInfo_Polygon(t *testing.T) {
	info, err := GetChainInfo("polygon")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ChainID != "137" {
		t.Errorf("expected chainID 137, got %s", info.ChainID)
	}
	if info.NativeToken != "MATIC" {
		t.Errorf("expected native token MATIC, got %s", info.NativeToken)
	}
}

func TestGetChainInfo_Invalid(t *testing.T) {
	_, err := GetChainInfo("solana")
	if err == nil {
		t.Error("expected error for unsupported chain")
	}
}

func TestGetChainInfo_CaseInsensitive(t *testing.T) {
	info, err := GetChainInfo("Arbitrum")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ChainID != "42161" {
		t.Errorf("expected chainID 42161, got %s", info.ChainID)
	}
}

func TestGetSupportedChains(t *testing.T) {
	chains := GetSupportedChains()
	if len(chains) != 5 {
		t.Errorf("expected 5 supported chains, got %d", len(chains))
	}
}

func TestDefaultChain(t *testing.T) {
	info := DefaultChain()
	if info.Name != "ethereum" {
		t.Errorf("expected default chain ethereum, got %s", info.Name)
	}
}
