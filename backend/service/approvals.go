package service

import (
	"encoding/json"
	"eth-sweeper/model"
	"fmt"
	"math/big"
	"strings"
)

// ERC-20 Approval event topic0: keccak256("Approval(address,address,uint256)")
const approvalEventTopic = "0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925"

// Threshold for "unlimited" approval: 2^128
var unlimitedThreshold = new(big.Int).Lsh(big.NewInt(1), 128)

type ApprovalsService struct {
	etherscan *EtherscanClient
}

func NewApprovalsService(etherscan *EtherscanClient) *ApprovalsService {
	return &ApprovalsService{etherscan: etherscan}
}

type etherscanLogEntry struct {
	Address          string   `json:"address"`
	Topics           []string `json:"topics"`
	Data             string   `json:"data"`
	BlockNumber      string   `json:"blockNumber"`
	TimeStamp        string   `json:"timeStamp"`
	TransactionHash  string   `json:"transactionHash"`
}

func (s *ApprovalsService) GetApprovals(address string) (*model.TokenApprovalsResponse, error) {
	// Pad owner address to 32 bytes for topic1 filter
	paddedOwner := "0x000000000000000000000000" + strings.TrimPrefix(strings.ToLower(address), "0x")

	resp, err := s.etherscan.callAPI(map[string]string{
		"module":    "logs",
		"action":    "getLogs",
		"fromBlock": "0",
		"toBlock":   "latest",
		"topic0":    approvalEventTopic,
		"topic1":    paddedOwner,
		"topic0_1_opr": "and",
	})
	if err != nil {
		return nil, fmt.Errorf("fetch approval logs: %w", err)
	}

	var logs []etherscanLogEntry
	if err := json.Unmarshal(resp.Result, &logs); err != nil {
		// No logs found is not an error
		return &model.TokenApprovalsResponse{
			Approvals:      []model.TokenApproval{},
			TotalCount:     0,
			UnlimitedCount: 0,
		}, nil
	}

	// Track latest approval per (token, spender) pair
	type approvalKey struct {
		token   string
		spender string
	}
	latestApprovals := make(map[approvalKey]*model.TokenApproval)

	for _, logEntry := range logs {
		if len(logEntry.Topics) < 3 {
			continue
		}

		tokenAddr := strings.ToLower(logEntry.Address)
		spenderAddr := "0x" + logEntry.Topics[2][26:] // extract address from 32-byte padded topic

		// Parse allowance from data field
		allowanceHex := strings.TrimPrefix(logEntry.Data, "0x")
		allowance := new(big.Int)
		allowance.SetString(allowanceHex, 16)

		// Skip zero/revoked approvals
		if allowance.Sign() == 0 {
			key := approvalKey{token: tokenAddr, spender: spenderAddr}
			delete(latestApprovals, key)
			continue
		}

		isUnlimited := allowance.Cmp(unlimitedThreshold) >= 0

		spenderName := ""
		if label := LookupAddress(spenderAddr); label != nil {
			spenderName = label.Name
		}

		key := approvalKey{token: tokenAddr, spender: spenderAddr}
		latestApprovals[key] = &model.TokenApproval{
			Token:       tokenAddr,
			Spender:     spenderAddr,
			SpenderName: spenderName,
			Allowance:   allowance.String(),
			IsUnlimited: isUnlimited,
			TxHash:      logEntry.TransactionHash,
			Timestamp:   unixToISO(logEntry.TimeStamp),
		}
	}

	// Fetch token info for each unique token address
	tokenNames := make(map[string][2]string) // address -> [name, symbol]
	for key := range latestApprovals {
		if _, exists := tokenNames[key.token]; !exists {
			tokenNames[key.token] = [2]string{"", ""}
		}
	}

	// Try to get token names from ERC-20 token info
	for tokenAddr := range tokenNames {
		name, symbol := s.fetchTokenInfo(tokenAddr)
		tokenNames[tokenAddr] = [2]string{name, symbol}
	}

	// Build response
	approvals := make([]model.TokenApproval, 0, len(latestApprovals))
	unlimitedCount := 0

	for key, approval := range latestApprovals {
		info := tokenNames[key.token]
		approval.TokenName = info[0]
		approval.TokenSymbol = info[1]
		if approval.IsUnlimited {
			unlimitedCount++
		}
		approvals = append(approvals, *approval)
	}

	return &model.TokenApprovalsResponse{
		Approvals:      approvals,
		TotalCount:     len(approvals),
		UnlimitedCount: unlimitedCount,
	}, nil
}

func (s *ApprovalsService) fetchTokenInfo(tokenAddr string) (string, string) {
	// Use Etherscan tokeninfo or a simple approach via token transfer lookup
	resp, err := s.etherscan.callAPI(map[string]string{
		"module":          "account",
		"action":          "tokentx",
		"contractaddress": tokenAddr,
		"page":            "1",
		"offset":          "1",
		"sort":            "desc",
	})
	if err != nil {
		return "", ""
	}

	var txs []model.EtherscanTokenTx
	if err := json.Unmarshal(resp.Result, &txs); err != nil || len(txs) == 0 {
		return "", ""
	}

	return txs[0].TokenName, txs[0].TokenSymbol
}
