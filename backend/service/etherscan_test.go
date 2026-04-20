package service

import "testing"

func TestNewEtherscanClientForChain(t *testing.T) {
	t.Setenv("ETHERSCAN_API_KEY", "test-key")

	client := NewEtherscanClientForChain("137")
	if client.chainID != "137" {
		t.Errorf("expected chainID 137, got %s", client.chainID)
	}
}

func TestNewEtherscanClient_DefaultsToMainnet(t *testing.T) {
	t.Setenv("ETHERSCAN_API_KEY", "test-key")

	client := NewEtherscanClient()
	if client.chainID != "1" {
		t.Errorf("expected default chainID 1, got %s", client.chainID)
	}
}

func TestClientFactory_GetClientOrDefault(t *testing.T) {
	t.Setenv("ETHERSCAN_API_KEY", "test-key")

	factory := NewClientFactory()

	client := factory.GetClientOrDefault("")
	if client.chainID != "1" {
		t.Errorf("expected default chainID 1, got %s", client.chainID)
	}

	client = factory.GetClientOrDefault("polygon")
	if client.chainID != "137" {
		t.Errorf("expected chainID 137, got %s", client.chainID)
	}

	client = factory.GetClientOrDefault("invalid-chain")
	if client.chainID != "1" {
		t.Errorf("expected fallback to chainID 1, got %s", client.chainID)
	}
}
