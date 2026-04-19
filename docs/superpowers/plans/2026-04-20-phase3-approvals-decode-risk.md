# Phase 3: Token Approvals + Contract Decode + Risk Score

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add ERC-20 token approval tracking with unlimited approval warnings, transaction input data decoding via 4byte.directory, and a 0-100 risk score based on mixer interaction, fraud labels, account age, and transaction patterns.

**Architecture:** Three independent features. Token approvals fetches ERC-20 `Approval` event logs via Etherscan, parses allowance amounts, and flags unlimited approvals. Contract decode uses 4byte.directory API to resolve function selectors from transaction input data. Risk score aggregates signals from labels, transaction history, and known risky addresses into a weighted 0-100 score. Each feature gets its own service file and frontend component.

**Tech Stack:** Go (Gin, Etherscan API V2, 4byte.directory API), React, TypeScript

---

## File Structure

| File | Action | Responsibility |
|------|--------|---------------|
| `backend/service/approvals.go` | Create | Fetch ERC-20 Approval events, parse allowance, detect unlimited |
| `backend/service/decode.go` | Create | Fetch tx input data, query 4byte.directory for function signature |
| `backend/service/risk.go` | Create | Compute 0-100 risk score from multiple signals |
| `backend/service/labels.go` | Modify | Add mixer/scam address labels (Tornado Cash, etc.) |
| `backend/model/types.go` | Modify | Add approval, decode, risk response types |
| `backend/handler/scan.go` | Modify | Add service fields, replace 3 stub handlers |
| `backend/main.go` | Modify | Wire 3 new services |
| `frontend/src/types/index.ts` | Modify | Add approval, decode, risk response types |
| `frontend/src/api/client.ts` | Modify | Update 3 return types from `unknown` |
| `frontend/src/components/TokenApprovalsCard.tsx` | Create | Approval list with unlimited warning badges |
| `frontend/src/components/RiskScoreCard.tsx` | Create | Risk score gauge with factor breakdown |
| `frontend/src/App.tsx` | Modify | Add TokenApprovalsCard, RiskScoreCard; wire contract decode into TransactionPanel |

---

### Task 1: Token Approvals Backend

**Files:**
- Modify: `backend/model/types.go`
- Create: `backend/service/approvals.go`
- Modify: `backend/handler/scan.go`
- Modify: `backend/main.go`

- [ ] **Step 1: Add approval types to model**

Add to `backend/model/types.go`:

```go
// Token approval types

type ApprovalRequest struct {
	Address string `json:"address" binding:"required"`
}

type TokenApproval struct {
	Token       string `json:"token"`        // token contract address
	TokenName   string `json:"token_name"`
	TokenSymbol string `json:"token_symbol"`
	Spender     string `json:"spender"`      // approved spender address
	SpenderName string `json:"spender_name"` // known label if any
	Allowance   string `json:"allowance"`    // human-readable amount
	IsUnlimited bool   `json:"is_unlimited"`
	TxHash      string `json:"tx_hash"`
	Timestamp   string `json:"timestamp"`
}

type TokenApprovalsResponse struct {
	Approvals      []TokenApproval `json:"approvals"`
	TotalCount     int             `json:"total_count"`
	UnlimitedCount int             `json:"unlimited_count"`
}
```

- [ ] **Step 2: Create approvals service**

Create `backend/service/approvals.go`:

```go
package service

import (
	"encoding/json"
	"eth-sweeper/model"
	"fmt"
	"math/big"
	"strings"
)

type ApprovalsService struct {
	etherscan *EtherscanClient
}

func NewApprovalsService(etherscan *EtherscanClient) *ApprovalsService {
	return &ApprovalsService{etherscan: etherscan}
}

// ERC-20 Approval event: Approval(address indexed owner, address indexed spender, uint256 value)
// Topic0: 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925
const approvalTopic = "0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925"

type etherscanLog struct {
	Address  string   `json:"address"`
	Topics   []string `json:"topics"`
	Data     string   `json:"data"`
	TxHash   string   `json:"transactionHash"`
	TimeStamp string  `json:"timeStamp"`
}

func (s *ApprovalsService) GetApprovals(address string) (*model.TokenApprovalsResponse, error) {
	address = strings.ToLower(address)

	// Fetch Approval events where the owner is the given address (topic1)
	paddedAddr := "0x000000000000000000000000" + address[2:]

	resp, err := s.etherscan.callAPI(map[string]string{
		"module":    "logs",
		"action":    "getLogs",
		"fromBlock": "0",
		"toBlock":   "latest",
		"topic0":    approvalTopic,
		"topic1":    paddedAddr,
		"topic0_1_opr": "and",
	})
	if err != nil {
		return nil, fmt.Errorf("fetch approval logs: %w", err)
	}

	var logs []etherscanLog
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
	latest := make(map[approvalKey]*model.TokenApproval)

	for _, log := range logs {
		if len(log.Topics) < 3 {
			continue
		}

		tokenAddr := strings.ToLower(log.Address)
		spender := "0x" + strings.ToLower(log.Topics[2][26:])
		data := strings.TrimPrefix(log.Data, "0x")

		allowance := new(big.Int)
		if data != "" {
			allowance.SetString(data, 16)
		}

		// Check if unlimited (>= 2^128, commonly max uint256)
		unlimited := new(big.Int).Lsh(big.NewInt(1), 128)
		isUnlimited := allowance.Cmp(unlimited) >= 0

		allowanceStr := allowance.String()
		if isUnlimited {
			allowanceStr = "unlimited"
		}

		// Look up spender label
		spenderName := ""
		if label := LookupAddress(spender); label != nil {
			spenderName = label.Name
		}

		key := approvalKey{token: tokenAddr, spender: spender}
		latest[key] = &model.TokenApproval{
			Token:       tokenAddr,
			TokenName:   "",
			TokenSymbol: "",
			Spender:     spender,
			SpenderName: spenderName,
			Allowance:   allowanceStr,
			IsUnlimited: isUnlimited,
			TxHash:      log.TxHash,
			Timestamp:   unixToISO(log.TimeStamp),
		}
	}

	// Build result — only include non-zero approvals
	zero := big.NewInt(0)
	var approvals []model.TokenApproval
	unlimitedCount := 0

	for _, a := range latest {
		if a.Allowance == "0" {
			continue // revoked
		}
		val := new(big.Int)
		if a.Allowance != "unlimited" {
			val.SetString(a.Allowance, 10)
			if val.Cmp(zero) == 0 {
				continue
			}
		}
		if a.IsUnlimited {
			unlimitedCount++
		}
		approvals = append(approvals, *a)
	}

	return &model.TokenApprovalsResponse{
		Approvals:      approvals,
		TotalCount:     len(approvals),
		UnlimitedCount: unlimitedCount,
	}, nil
}
```

Note: `unixToISO` and `LookupAddress` are already available in the `service` package from `etherscan.go` and `labels.go`.

- [ ] **Step 3: Update Handler and main.go**

In `backend/handler/scan.go`, add `approvals *service.ApprovalsService` field to Handler, update NewHandler, replace the GetTokenApprovals stub:

```go
func (h *Handler) GetTokenApprovals(c *gin.Context) {
	var req model.ApprovalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	req.Address = strings.ToLower(strings.TrimSpace(req.Address))
	if !isValidEthAddress(req.Address) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Ethereum address"})
		return
	}

	resp, err := h.approvals.GetApprovals(req.Address)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get approvals: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}
```

In `backend/main.go`, add `approvalsService := service.NewApprovalsService(etherscanClient)` and pass to NewHandler.

- [ ] **Step 4: Verify and commit**

```bash
cd backend && go build ./... && go vet ./...
git add service/approvals.go model/types.go handler/scan.go main.go
git commit -m "feat: add ERC-20 token approval tracking with unlimited detection"
```

---

### Task 2: Contract Decode Backend

**Files:**
- Modify: `backend/model/types.go`
- Create: `backend/service/decode.go`
- Modify: `backend/handler/scan.go`
- Modify: `backend/main.go`

- [ ] **Step 1: Add decode types to model**

Add to `backend/model/types.go`:

```go
// Contract decode types

type DecodeRequest struct {
	TxHash string `json:"tx_hash" binding:"required"`
}

type DecodedFunction struct {
	Selector  string `json:"selector"`   // "0xa9059cbb"
	Signature string `json:"signature"`  // "transfer(address,uint256)"
	Name      string `json:"name"`       // "transfer"
}

type DecodeResponse struct {
	TxHash   string           `json:"tx_hash"`
	To       string           `json:"to"`
	InputData string          `json:"input_data"`
	Function *DecodedFunction `json:"function"`
}
```

- [ ] **Step 2: Create decode service**

Create `backend/service/decode.go`:

```go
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

type etherscanTxDetail struct {
	Hash  string `json:"hash"`
	To    string `json:"to"`
	Input string `json:"input"`
}

func (s *DecodeService) Decode(txHash string) (*model.DecodeResponse, error) {
	// Step 1: Get transaction details via Etherscan
	resp, err := s.etherscan.callAPI(map[string]string{
		"module": "proxy",
		"action": "eth_getTransactionByHash",
		"txhash": txHash,
	})
	if err != nil {
		return nil, fmt.Errorf("fetch transaction: %w", err)
	}

	var txDetail etherscanTxDetail
	if err := json.Unmarshal(resp.Result, &txDetail); err != nil {
		return nil, fmt.Errorf("decode transaction: %w", err)
	}

	input := txDetail.Input
	result := &model.DecodeResponse{
		TxHash:    txHash,
		To:        strings.ToLower(txDetail.To),
		InputData: input,
		Function:  nil,
	}

	// If input is empty or just "0x", it's a plain ETH transfer
	if input == "" || input == "0x" {
		return result, nil
	}

	// Step 2: Extract the 4-byte selector
	if len(input) < 10 {
		return result, nil
	}
	selector := input[:10] // "0x" + 8 hex chars

	// Step 3: Query 4byte.directory API
	sig, err := s.lookup4byte(selector)
	if err != nil {
		// Non-fatal: return result without decoded function
		return result, nil
	}

	if sig != "" {
		name := sig
		if idx := strings.Index(sig, "("); idx > 0 {
			name = sig[:idx]
		}
		result.Function = &model.DecodedFunction{
			Selector:  selector,
			Signature: sig,
			Name:      name,
		}
	}

	return result, nil
}

type fourByteResult struct {
	Results []struct {
		TextSignature string `json:"text_signature"`
	} `json:"results"`
}

func (s *DecodeService) lookup4byte(selector string) (string, error) {
	selector = strings.TrimPrefix(selector, "0x")
	url := fmt.Sprintf("https://www.4byte.directory/api/v1/signatures/?hex_signature=0x%s&ordering=created_at", selector)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("4byte returned status %d", resp.StatusCode)
	}

	var result fourByteResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if len(result.Results) == 0 {
		return "", nil
	}

	return result.Results[0].TextSignature, nil
}
```

- [ ] **Step 3: Update Handler and main.go**

In `backend/handler/scan.go`, add `decode *service.DecodeService` field, update NewHandler, replace DecodeContract stub:

```go
func (h *Handler) DecodeContract(c *gin.Context) {
	var req model.DecodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	resp, err := h.decode.Decode(req.TxHash)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}
```

In `backend/main.go`, add `decodeService := service.NewDecodeService(etherscanClient)` and pass to NewHandler.

- [ ] **Step 4: Verify and commit**

```bash
cd backend && go build ./... && go vet ./...
git add service/decode.go model/types.go handler/scan.go main.go
git commit -m "feat: add contract function decode via 4byte.directory"
```

---

### Task 3: Risk Score Backend

**Files:**
- Modify: `backend/service/labels.go`
- Modify: `backend/model/types.go`
- Create: `backend/service/risk.go`
- Modify: `backend/handler/scan.go`
- Modify: `backend/main.go`

- [ ] **Step 1: Add mixer and scam labels**

Add to `backend/service/labels.go` before the closing `}` of the `knownAddresses` map:

```go
	// ===== Mixers =====

	// Tornado Cash
	"0x12d66f87a04a9e220743712ce6d9bb1b5616b8fc": {Tag: "mixer", Name: "Tornado Cash 0.1 ETH"},
	"0x47ce0c6ed5b0ce3d3a51fdb1c52dc66a7c3c2936": {Tag: "mixer", Name: "Tornado Cash 1 ETH"},
	"0x910cbd523d972eb0a6f4cae4618ad62622b39dbf": {Tag: "mixer", Name: "Tornado Cash 10 ETH"},
	"0xa160cdab225685da1d56aa342ad8841c3b53f291": {Tag: "mixer", Name: "Tornado Cash 100 ETH"},
	"0xd90e2f925da726b50c4ed8d0fb90ad053324f31b": {Tag: "mixer", Name: "Tornado Cash Router"},

	// ===== Known Scam/Fraud =====

	"0x00000000a991c429ee2ec6df19d40fe0c80088b8": {Tag: "scam", Name: "Known Phishing"},
	"0x0000000000a991c429ee2ec6df19d40fe0c80088": {Tag: "scam", Name: "Known Phishing"},
```

- [ ] **Step 2: Add risk types to model**

Add to `backend/model/types.go`:

```go
// Risk score types

type RiskRequest struct {
	Address string `json:"address" binding:"required"`
}

type RiskFactor struct {
	Name   string `json:"name"`
	Score  int    `json:"score"`  // contribution to total (0-100)
	Detail string `json:"detail"`
}

type RiskScoreResponse struct {
	Address    string       `json:"address"`
	Score      int          `json:"score"` // 0-100, higher = riskier
	Level      string       `json:"level"` // "low", "medium", "high", "critical"
	Factors    []RiskFactor `json:"factors"`
}
```

- [ ] **Step 3: Create risk service**

Create `backend/service/risk.go`:

```go
package service

import (
	"eth-sweeper/model"
	"fmt"
	"math/big"
	"strings"
	"time"
)

type RiskService struct {
	etherscan *EtherscanClient
}

func NewRiskService(etherscan *EtherscanClient) *RiskService {
	return &RiskService{etherscan: etherscan}
}

func (s *RiskService) Evaluate(address string) (*model.RiskScoreResponse, error) {
	address = strings.ToLower(address)

	txs, err := s.etherscan.FetchNormalTxRaw(address, 1, 10000)
	if err != nil {
		return nil, fmt.Errorf("fetch transactions: %w", err)
	}

	var factors []model.RiskFactor
	totalScore := 0

	// Factor 1: Direct label check (is this address itself flagged?)
	if label := LookupAddress(address); label != nil {
		if label.Tag == "mixer" {
			factors = append(factors, model.RiskFactor{
				Name:   "已知混幣器地址",
				Score:  80,
				Detail: fmt.Sprintf("此地址為 %s", label.Name),
			})
			totalScore += 80
		} else if label.Tag == "scam" {
			factors = append(factors, model.RiskFactor{
				Name:   "已知詐騙地址",
				Score:  90,
				Detail: fmt.Sprintf("此地址為 %s", label.Name),
			})
			totalScore += 90
		}
	}

	// Factor 2: Interaction with mixer addresses
	mixerInteractions := 0
	mixerNames := make(map[string]bool)
	for _, tx := range txs {
		counterparty := strings.ToLower(tx.To)
		if strings.ToLower(tx.From) != address {
			counterparty = strings.ToLower(tx.From)
		}
		if label := LookupAddress(counterparty); label != nil && label.Tag == "mixer" {
			mixerInteractions++
			mixerNames[label.Name] = true
		}
	}
	if mixerInteractions > 0 {
		score := min(mixerInteractions*10, 40)
		names := make([]string, 0, len(mixerNames))
		for n := range mixerNames {
			names = append(names, n)
		}
		factors = append(factors, model.RiskFactor{
			Name:   "混幣器互動",
			Score:  score,
			Detail: fmt.Sprintf("與 %s 有 %d 筆交易", strings.Join(names, ", "), mixerInteractions),
		})
		totalScore += score
	}

	// Factor 3: Interaction with scam addresses
	scamInteractions := 0
	for _, tx := range txs {
		counterparty := strings.ToLower(tx.To)
		if strings.ToLower(tx.From) != address {
			counterparty = strings.ToLower(tx.From)
		}
		if label := LookupAddress(counterparty); label != nil && label.Tag == "scam" {
			scamInteractions++
		}
	}
	if scamInteractions > 0 {
		score := min(scamInteractions*15, 30)
		factors = append(factors, model.RiskFactor{
			Name:   "詐騙地址互動",
			Score:  score,
			Detail: fmt.Sprintf("與已知詐騙地址有 %d 筆交易", scamInteractions),
		})
		totalScore += score
	}

	// Factor 4: Account age (newer = riskier)
	if len(txs) > 0 {
		// Find earliest tx
		var earliestTime int64
		for _, tx := range txs {
			ts := new(big.Int)
			ts.SetString(tx.TimeStamp, 10)
			t := ts.Int64()
			if earliestTime == 0 || t < earliestTime {
				earliestTime = t
			}
		}
		accountAge := time.Since(time.Unix(earliestTime, 0))
		if accountAge < 30*24*time.Hour {
			factors = append(factors, model.RiskFactor{
				Name:   "帳戶過新",
				Score:  15,
				Detail: "帳戶年齡不足 30 天",
			})
			totalScore += 15
		} else if accountAge < 90*24*time.Hour {
			factors = append(factors, model.RiskFactor{
				Name:   "帳戶較新",
				Score:  5,
				Detail: "帳戶年齡不足 90 天",
			})
			totalScore += 5
		}
	}

	// Factor 5: High-frequency transactions (>100 tx in recent month)
	now := time.Now().Unix()
	recentMonth := now - 30*24*3600
	recentCount := 0
	for _, tx := range txs {
		ts := new(big.Int)
		ts.SetString(tx.TimeStamp, 10)
		if ts.Int64() > recentMonth {
			recentCount++
		}
	}
	if recentCount > 100 {
		factors = append(factors, model.RiskFactor{
			Name:   "高頻交易",
			Score:  10,
			Detail: fmt.Sprintf("近 30 天有 %d 筆交易", recentCount),
		})
		totalScore += 10
	}

	// Cap at 100
	if totalScore > 100 {
		totalScore = 100
	}

	level := "low"
	if totalScore >= 75 {
		level = "critical"
	} else if totalScore >= 50 {
		level = "high"
	} else if totalScore >= 25 {
		level = "medium"
	}

	if len(factors) == 0 {
		factors = append(factors, model.RiskFactor{
			Name:   "無風險訊號",
			Score:  0,
			Detail: "未偵測到可疑活動",
		})
	}

	return &model.RiskScoreResponse{
		Address: address,
		Score:   totalScore,
		Level:   level,
		Factors: factors,
	}, nil
}
```

- [ ] **Step 4: Update Handler and main.go**

In `backend/handler/scan.go`, add `risk *service.RiskService` field, update NewHandler, replace GetRiskScore stub:

```go
func (h *Handler) GetRiskScore(c *gin.Context) {
	var req model.RiskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	req.Address = strings.ToLower(strings.TrimSpace(req.Address))
	if !isValidEthAddress(req.Address) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Ethereum address"})
		return
	}

	resp, err := h.risk.Evaluate(req.Address)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to evaluate risk: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}
```

In `backend/main.go`, add `riskService := service.NewRiskService(etherscanClient)` and pass to NewHandler.

- [ ] **Step 5: Verify and commit**

```bash
cd backend && go build ./... && go vet ./...
git add service/risk.go service/labels.go model/types.go handler/scan.go main.go
git commit -m "feat: add risk score evaluation with mixer/scam/age/frequency signals"
```

---

### Task 4: Frontend Types and API Client Updates

**Files:**
- Modify: `frontend/src/types/index.ts`
- Modify: `frontend/src/api/client.ts`

- [ ] **Step 1: Add approval, decode, risk types**

Add to `frontend/src/types/index.ts`:

```typescript
// Token approval types

export interface TokenApproval {
  token: string;
  token_name: string;
  token_symbol: string;
  spender: string;
  spender_name: string;
  allowance: string;
  is_unlimited: boolean;
  tx_hash: string;
  timestamp: string;
}

export interface TokenApprovalsResponse {
  approvals: TokenApproval[];
  total_count: number;
  unlimited_count: number;
}

// Contract decode types

export interface DecodedFunction {
  selector: string;
  signature: string;
  name: string;
}

export interface DecodeResponse {
  tx_hash: string;
  to: string;
  input_data: string;
  function: DecodedFunction | null;
}

// Risk score types

export interface RiskFactor {
  name: string;
  score: number;
  detail: string;
}

export interface RiskScoreResponse {
  address: string;
  score: number;
  level: string;
  factors: RiskFactor[];
}
```

- [ ] **Step 2: Update API client return types**

In `frontend/src/api/client.ts`:

Add `TokenApprovalsResponse`, `DecodeResponse`, `RiskScoreResponse` to the import from `'../types'`.

Update the three functions:

```typescript
export async function getTokenApprovals(address: string): Promise<TokenApprovalsResponse> {
  return post<TokenApprovalsResponse>('/token-approvals', { address });
}

export async function getRiskScore(address: string): Promise<RiskScoreResponse> {
  return post<RiskScoreResponse>('/risk-score', { address });
}

export async function decodeContract(txHash: string): Promise<DecodeResponse> {
  return post<DecodeResponse>('/contract-decode', { tx_hash: txHash });
}
```

- [ ] **Step 3: Verify and commit**

```bash
cd frontend && npx tsc --noEmit
git add src/types/index.ts src/api/client.ts
git commit -m "feat: add approval, decode, and risk score types and API functions"
```

---

### Task 5: Token Approvals Frontend Component

**Files:**
- Create: `frontend/src/components/TokenApprovalsCard.tsx`
- Modify: `frontend/src/App.tsx`

- [ ] **Step 1: Create TokenApprovalsCard**

Create `frontend/src/components/TokenApprovalsCard.tsx`:

```tsx
import { useState, useEffect } from 'react';
import { getTokenApprovals } from '../api/client';
import type { TokenApprovalsResponse } from '../types';

interface TokenApprovalsCardProps {
  address: string;
}

export default function TokenApprovalsCard({ address }: TokenApprovalsCardProps) {
  const [data, setData] = useState<TokenApprovalsResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    setLoading(true);
    setError('');
    setData(null);
    getTokenApprovals(address)
      .then(setData)
      .catch((err) => setError(err instanceof Error ? err.message : 'Failed to load approvals'))
      .finally(() => setLoading(false));
  }, [address]);

  if (loading) {
    return (
      <div className="bg-gray-900 rounded-xl p-6 border border-gray-800">
        <h3 className="text-sm font-medium text-gray-400 mb-3">代幣授權追蹤</h3>
        <p className="text-gray-500 text-sm">載入中...</p>
      </div>
    );
  }

  if (error) {
    return (
      <div className="bg-gray-900 rounded-xl p-6 border border-gray-800">
        <h3 className="text-sm font-medium text-gray-400 mb-3">代幣授權追蹤</h3>
        <p className="text-red-400 text-sm">{error}</p>
      </div>
    );
  }

  if (!data || data.total_count === 0) {
    return (
      <div className="bg-gray-900 rounded-xl p-6 border border-gray-800">
        <h3 className="text-sm font-medium text-gray-400 mb-3">代幣授權追蹤</h3>
        <p className="text-gray-500 text-sm">無活躍的代幣授權</p>
      </div>
    );
  }

  return (
    <div className="bg-gray-900 rounded-xl p-6 border border-gray-800 space-y-4">
      <div className="flex items-center justify-between">
        <h3 className="text-sm font-medium text-gray-400">代幣授權追蹤</h3>
        <div className="flex items-center gap-3 text-xs">
          <span className="text-gray-500">共 {data.total_count} 筆</span>
          {data.unlimited_count > 0 && (
            <span className="px-2 py-0.5 bg-red-900/40 text-red-400 rounded-full">
              {data.unlimited_count} 筆無限授權
            </span>
          )}
        </div>
      </div>

      <div className="space-y-2 max-h-64 overflow-y-auto">
        {data.approvals.map((approval, i) => (
          <div
            key={`${approval.token}-${approval.spender}-${i}`}
            className={`p-3 rounded-lg border ${
              approval.is_unlimited
                ? 'bg-red-950/30 border-red-900/50'
                : 'bg-gray-800 border-gray-700'
            }`}
          >
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <span className="font-mono text-sm text-white">
                  {approval.token_symbol || approval.token.slice(0, 10) + '...'}
                </span>
                {approval.is_unlimited && (
                  <span className="px-1.5 py-0.5 text-[10px] font-medium bg-red-600 text-white rounded">
                    無限授權
                  </span>
                )}
              </div>
              <a
                href={`https://etherscan.io/tx/${approval.tx_hash}`}
                target="_blank"
                rel="noopener noreferrer"
                className="text-xs text-indigo-400 hover:underline"
              >
                查看 ↗
              </a>
            </div>
            <div className="mt-1 text-xs text-gray-400">
              <span>授權給：</span>
              <span className="font-mono text-gray-300">
                {approval.spender_name || `${approval.spender.slice(0, 8)}...${approval.spender.slice(-6)}`}
              </span>
            </div>
            <div className="mt-0.5 text-xs text-gray-500">
              {approval.allowance === 'unlimited' ? '無限額度' : `額度：${approval.allowance}`}
              {' · '}
              {new Date(approval.timestamp).toLocaleDateString('zh-TW')}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
```

- [ ] **Step 2: Add to App.tsx**

In `frontend/src/App.tsx`:

1. Add import: `import TokenApprovalsCard from './components/TokenApprovalsCard';`
2. Add `<TokenApprovalsCard address={currentAddress} />` after `<GasAnalyticsCard>` inside the `{currentAddress && !loading && hasResults && (...)}` block.

- [ ] **Step 3: Verify and commit**

```bash
cd frontend && npx tsc --noEmit
git add src/components/TokenApprovalsCard.tsx src/App.tsx
git commit -m "feat: add token approvals card with unlimited approval warnings"
```

---

### Task 6: Risk Score Frontend Component

**Files:**
- Create: `frontend/src/components/RiskScoreCard.tsx`
- Modify: `frontend/src/App.tsx`

- [ ] **Step 1: Create RiskScoreCard**

Create `frontend/src/components/RiskScoreCard.tsx`:

```tsx
import { useState, useEffect } from 'react';
import { getRiskScore } from '../api/client';
import type { RiskScoreResponse } from '../types';

interface RiskScoreCardProps {
  address: string;
}

const levelColors: Record<string, { bg: string; text: string; bar: string }> = {
  low: { bg: 'bg-green-900/30', text: 'text-green-400', bar: 'bg-green-500' },
  medium: { bg: 'bg-yellow-900/30', text: 'text-yellow-400', bar: 'bg-yellow-500' },
  high: { bg: 'bg-orange-900/30', text: 'text-orange-400', bar: 'bg-orange-500' },
  critical: { bg: 'bg-red-900/30', text: 'text-red-400', bar: 'bg-red-500' },
};

const levelLabels: Record<string, string> = {
  low: '低風險',
  medium: '中風險',
  high: '高風險',
  critical: '極高風險',
};

export default function RiskScoreCard({ address }: RiskScoreCardProps) {
  const [data, setData] = useState<RiskScoreResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    setLoading(true);
    setError('');
    setData(null);
    getRiskScore(address)
      .then(setData)
      .catch((err) => setError(err instanceof Error ? err.message : 'Failed to load risk score'))
      .finally(() => setLoading(false));
  }, [address]);

  if (loading) {
    return (
      <div className="bg-gray-900 rounded-xl p-6 border border-gray-800">
        <h3 className="text-sm font-medium text-gray-400 mb-3">風險評分</h3>
        <p className="text-gray-500 text-sm">載入中...</p>
      </div>
    );
  }

  if (error) {
    return (
      <div className="bg-gray-900 rounded-xl p-6 border border-gray-800">
        <h3 className="text-sm font-medium text-gray-400 mb-3">風險評分</h3>
        <p className="text-red-400 text-sm">{error}</p>
      </div>
    );
  }

  if (!data) return null;

  const colors = levelColors[data.level] || levelColors.low;

  return (
    <div className="bg-gray-900 rounded-xl p-6 border border-gray-800 space-y-4">
      <div className="flex items-center justify-between">
        <h3 className="text-sm font-medium text-gray-400">風險評分</h3>
        <span className={`px-2 py-0.5 text-xs font-medium rounded-full ${colors.bg} ${colors.text}`}>
          {levelLabels[data.level] || data.level}
        </span>
      </div>

      {/* Score bar */}
      <div className="space-y-2">
        <div className="flex items-end justify-between">
          <span className={`text-3xl font-bold ${colors.text}`}>{data.score}</span>
          <span className="text-xs text-gray-500">/ 100</span>
        </div>
        <div className="h-2 bg-gray-800 rounded-full overflow-hidden">
          <div
            className={`h-full rounded-full transition-all duration-500 ${colors.bar}`}
            style={{ width: `${data.score}%` }}
          />
        </div>
      </div>

      {/* Factors */}
      <div className="space-y-2">
        {data.factors.map((factor, i) => (
          <div key={i} className="flex items-center justify-between p-2 bg-gray-800 rounded-lg">
            <div>
              <p className="text-sm text-white">{factor.name}</p>
              <p className="text-xs text-gray-500">{factor.detail}</p>
            </div>
            {factor.score > 0 && (
              <span className="text-sm font-mono text-red-400">+{factor.score}</span>
            )}
          </div>
        ))}
      </div>
    </div>
  );
}
```

- [ ] **Step 2: Add to App.tsx**

In `frontend/src/App.tsx`:

1. Add import: `import RiskScoreCard from './components/RiskScoreCard';`
2. Add `<RiskScoreCard address={currentAddress} />` after `<TokenApprovalsCard>`.

- [ ] **Step 3: Verify and commit**

```bash
cd frontend && npx tsc --noEmit
git add src/components/RiskScoreCard.tsx src/App.tsx
git commit -m "feat: add risk score card with factor breakdown"
```

---

### Task 7: End-to-End Verification

- [ ] **Step 1: Verify backend compiles and passes vet**

```bash
cd backend && go build ./... && go vet ./...
```

- [ ] **Step 2: Verify frontend compiles and builds**

```bash
cd frontend && npx tsc --noEmit && npx vite build
```

- [ ] **Step 3: Verify all commits on branch**

```bash
git log --oneline -10
```
Expected: 6 new commits for Phase 3 features.

- [ ] **Step 4: Verify routes match**

Check `backend/main.go` routes match `frontend/src/api/client.ts`:
- `POST /api/token-approvals` → `getTokenApprovals(address)`
- `POST /api/contract-decode` → `decodeContract(txHash)`
- `POST /api/risk-score` → `getRiskScore(address)`

- [ ] **Step 5: Verify no remaining stubs**

Check `backend/handler/scan.go` — all TODO stubs should be replaced with real implementations. No `StatusNotImplemented` responses should remain.
