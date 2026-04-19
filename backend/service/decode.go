package service

import (
	"encoding/json"
	"eth-sweeper/model"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type DecodeService struct {
	etherscan  *EtherscanClient
	httpClient *http.Client
}

func NewDecodeService(etherscan *EtherscanClient) *DecodeService {
	return &DecodeService{
		etherscan: etherscan,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type etherscanTxResult struct {
	To    string `json:"to"`
	Input string `json:"input"`
}

type fourByteResult struct {
	ID            int    `json:"id"`
	TextSignature string `json:"text_signature"`
}

type fourByteResponse struct {
	Count   int              `json:"count"`
	Results []fourByteResult `json:"results"`
}

func (s *DecodeService) Decode(txHash string) (*model.DecodeResponse, error) {
	// Get transaction details via Etherscan proxy
	resp, err := s.etherscan.callAPI(map[string]string{
		"module": "proxy",
		"action": "eth_getTransactionByHash",
		"txhash": txHash,
	})
	if err != nil {
		return nil, fmt.Errorf("fetch transaction: %w", err)
	}

	var txResult etherscanTxResult
	if err := json.Unmarshal(resp.Result, &txResult); err != nil {
		return nil, fmt.Errorf("decode transaction: %w", err)
	}

	response := &model.DecodeResponse{
		TxHash:    txHash,
		To:        strings.ToLower(txResult.To),
		InputData: txResult.Input,
	}

	// Need at least 4 bytes (8 hex chars + "0x" prefix = 10 chars)
	if len(txResult.Input) < 10 {
		return response, nil
	}

	selector := txResult.Input[2:10]

	// Query 4byte.directory
	decoded, err := s.lookup4Byte(selector)
	if err != nil {
		// Non-fatal: return response without function decode
		response.Function = &model.DecodedFunction{
			Selector: "0x" + selector,
		}
		return response, nil
	}

	response.Function = decoded
	return response, nil
}

func (s *DecodeService) lookup4Byte(selector string) (*model.DecodedFunction, error) {
	url := fmt.Sprintf("https://www.4byte.directory/api/v1/signatures/?hex_signature=0x%s&ordering=created_at", selector)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create 4byte request: %w", err)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call 4byte.directory: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("4byte.directory returned status %d", resp.StatusCode)
	}

	var result fourByteResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode 4byte response: %w", err)
	}

	if result.Count == 0 || len(result.Results) == 0 {
		return &model.DecodedFunction{
			Selector: "0x" + selector,
		}, nil
	}

	signature := result.Results[0].TextSignature
	// Extract function name from signature (e.g., "transfer(address,uint256)" -> "transfer")
	name := signature
	if idx := strings.Index(signature, "("); idx > 0 {
		name = signature[:idx]
	}

	return &model.DecodedFunction{
		Selector:  "0x" + selector,
		Signature: signature,
		Name:      name,
	}, nil
}
