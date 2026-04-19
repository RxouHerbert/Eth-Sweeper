package service

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"golang.org/x/crypto/sha3"
)

type ENSService struct {
	etherscan *EtherscanClient
}

func NewENSService(etherscan *EtherscanClient) *ENSService {
	return &ENSService{etherscan: etherscan}
}

func (s *ENSService) Resolve(name string) (string, error) {
	name = strings.TrimSpace(strings.ToLower(name))
	if !strings.HasSuffix(name, ".eth") {
		return "", fmt.Errorf("invalid ENS name: must end with .eth")
	}

	ensRegistry := "0x00000000000C2E074eC69A0dFb2997BA6C7d2e1e"
	nodeHash := namehash(name)

	resolverData := "0x0178b8bf" + hex.EncodeToString(nodeHash[:])
	resolverResp, err := s.ethCall(ensRegistry, resolverData)
	if err != nil {
		return "", fmt.Errorf("failed to get resolver: %w", err)
	}

	resolverAddr := parseAddress(resolverResp)
	if resolverAddr == "" || resolverAddr == "0x0000000000000000000000000000000000000000" {
		return "", fmt.Errorf("no resolver found for %s", name)
	}

	addrData := "0x3b3b57de" + hex.EncodeToString(nodeHash[:])
	addrResp, err := s.ethCall(resolverAddr, addrData)
	if err != nil {
		return "", fmt.Errorf("failed to resolve address: %w", err)
	}

	address := parseAddress(addrResp)
	if address == "" || address == "0x0000000000000000000000000000000000000000" {
		return "", fmt.Errorf("no address found for %s", name)
	}

	return address, nil
}

func (s *ENSService) ethCall(to, data string) (string, error) {
	resp, err := s.etherscan.callAPI(map[string]string{
		"module": "proxy",
		"action": "eth_call",
		"to":     to,
		"data":   data,
		"tag":    "latest",
	})
	if err != nil {
		return "", err
	}

	var result string
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return "", fmt.Errorf("decode eth_call result: %w", err)
	}

	return result, nil
}

func namehash(name string) [32]byte {
	var node [32]byte
	if name == "" {
		return node
	}
	labels := strings.Split(name, ".")
	for i := len(labels) - 1; i >= 0; i-- {
		labelHash := keccak256([]byte(labels[i]))
		combined := append(node[:], labelHash[:]...)
		node = keccak256(combined)
	}
	return node
}

func keccak256(data []byte) [32]byte {
	h := sha3.NewLegacyKeccak256()
	h.Write(data)
	var result [32]byte
	h.Sum(result[:0])
	return result
}

func parseAddress(hexStr string) string {
	hexStr = strings.TrimPrefix(hexStr, "0x")
	if len(hexStr) < 64 {
		return ""
	}
	addr := hexStr[24:64]
	return "0x" + strings.ToLower(addr)
}
