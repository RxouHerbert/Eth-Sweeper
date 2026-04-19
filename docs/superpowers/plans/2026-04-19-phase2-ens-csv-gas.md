# Phase 2: ENS Resolution + CSV Export + Gas Analytics

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add ENS name resolution to the address input, CSV export for transaction records, and gas spending analytics with visualization.

**Architecture:** Three independent features sharing the existing EtherscanClient and Handler. ENS resolution uses Etherscan's `eth_call` proxy to call the ENS PublicResolver. CSV export reuses `GetTransactions` and streams CSV. Gas analytics adds `gasUsed`/`gasPrice` fields to the normal tx model and computes monthly breakdowns. Each feature gets its own service file, handler methods, and frontend component.

**Tech Stack:** Go (Gin, encoding/csv), React, TypeScript, Recharts (bar chart for gas), existing Etherscan API V2

---

## File Structure

| File | Action | Responsibility |
|------|--------|---------------|
| `backend/service/ens.go` | Create | ENS resolution via Etherscan eth_call proxy |
| `backend/service/csv.go` | Create | Transaction → CSV conversion |
| `backend/service/gas.go` | Create | Gas analytics computation (totals, monthly breakdown) |
| `backend/model/types.go` | Modify | Add GasUsed/GasPrice to EtherscanNormalTx, add gas analytics response types, add ENS types |
| `backend/handler/scan.go` | Modify | Replace stub handlers with real implementations |
| `backend/main.go` | Modify | Wire new services into Handler |
| `frontend/src/types/index.ts` | Modify | Add GasAnalytics types, ENS response type |
| `frontend/src/api/client.ts` | Modify | Update return types from `unknown` to concrete types |
| `frontend/src/components/AddressInput.tsx` | Modify | Add ENS name support (detect `.eth`, resolve before scan) |
| `frontend/src/components/GasAnalyticsCard.tsx` | Create | Gas spending visualization with Recharts |
| `frontend/src/App.tsx` | Modify | Add GasAnalyticsCard, CSV export button, wire ENS resolution |

---

### Task 1: ENS Resolution Backend

**Files:**
- Create: `backend/service/ens.go`
- Modify: `backend/model/types.go`
- Modify: `backend/handler/scan.go`
- Modify: `backend/main.go`

- [ ] **Step 1: Add ENS types to model**

Add to `backend/model/types.go` after the existing types:

```go
// ENS types

type ENSRequest struct {
	Name string `json:"name" binding:"required"`
}

type ENSResponse struct {
	Address string `json:"address"`
	Name    string `json:"name"`
}
```

- [ ] **Step 2: Create ENS service**

Create `backend/service/ens.go`:

```go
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

// Resolve resolves an ENS name to an Ethereum address using Etherscan's eth_call proxy.
// It calls the ENS Public Resolver's addr(bytes32) function.
func (s *ENSService) Resolve(name string) (string, error) {
	name = strings.TrimSpace(strings.ToLower(name))
	if !strings.HasSuffix(name, ".eth") {
		return "", fmt.Errorf("invalid ENS name: must end with .eth")
	}

	// Step 1: Get the resolver for this name via ENS Registry
	// ENS Registry address on mainnet
	ensRegistry := "0x00000000000C2E074eC69A0dFb2997BA6C7d2e1e"
	nodeHash := namehash(name)

	// Call resolver(bytes32 node) on the ENS Registry
	// Function selector: 0x0178b8bf
	resolverData := "0x0178b8bf" + hex.EncodeToString(nodeHash[:])

	resolverResp, err := s.ethCall(ensRegistry, resolverData)
	if err != nil {
		return "", fmt.Errorf("failed to get resolver: %w", err)
	}

	resolverAddr := parseAddress(resolverResp)
	if resolverAddr == "" || resolverAddr == "0x0000000000000000000000000000000000000000" {
		return "", fmt.Errorf("no resolver found for %s", name)
	}

	// Step 2: Call addr(bytes32 node) on the resolver
	// Function selector: 0x3b3b57de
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

// namehash implements the ENS namehash algorithm (EIP-137).
func namehash(name string) [32]byte {
	var node [32]byte // starts as 0x00...00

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

// parseAddress extracts a 20-byte address from a 32-byte ABI-encoded response.
func parseAddress(hexStr string) string {
	hexStr = strings.TrimPrefix(hexStr, "0x")
	if len(hexStr) < 64 {
		return ""
	}
	// Address is in the last 40 chars of the 64-char word
	addr := hexStr[24:64]
	return "0x" + strings.ToLower(addr)
}
```

- [ ] **Step 3: Add `go get golang.org/x/crypto` dependency**

Run:
```bash
cd backend && go get golang.org/x/crypto && go mod tidy
```

Note: `golang.org/x/crypto` is already in go.mod (used by bcrypt), so the `sha3` sub-package should already be available. Run `go mod tidy` to confirm.

- [ ] **Step 4: Update Handler to use ENSService**

Modify `backend/handler/scan.go`:

1. Add `ens` field to the Handler struct:
```go
type Handler struct {
	etherscan *service.EtherscanClient
	graph     *service.GraphService
	ens       *service.ENSService
}

func NewHandler(etherscan *service.EtherscanClient, graph *service.GraphService, ens *service.ENSService) *Handler {
	return &Handler{
		etherscan: etherscan,
		graph:     graph,
		ens:       ens,
	}
}
```

2. Replace the `ResolveENS` stub:
```go
func (h *Handler) ResolveENS(c *gin.Context) {
	var req model.ENSRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	address, err := h.ens.Resolve(req.Name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.ENSResponse{
		Address: address,
		Name:    req.Name,
	})
}
```

- [ ] **Step 5: Update main.go to wire ENSService**

In `backend/main.go`, after `graphService` initialization:
```go
ensService := service.NewENSService(etherscanClient)
```

Update the Handler constructor call:
```go
h := handler.NewHandler(etherscanClient, graphService, ensService)
```

- [ ] **Step 6: Verify backend compiles**

Run:
```bash
cd backend && go build ./... && go vet ./...
```
Expected: clean output, no errors.

- [ ] **Step 7: Commit**

```bash
cd backend
git add service/ens.go model/types.go handler/scan.go main.go go.mod go.sum
git commit -m "feat: add ENS name resolution via Etherscan eth_call proxy"
```

---

### Task 2: ENS Frontend Integration

**Files:**
- Modify: `frontend/src/types/index.ts`
- Modify: `frontend/src/api/client.ts`
- Modify: `frontend/src/components/AddressInput.tsx`

- [ ] **Step 1: Add ENS response type**

In `frontend/src/types/index.ts`, add after the existing types:

```typescript
export interface ENSResponse {
  address: string;
  name: string;
}
```

- [ ] **Step 2: Update API client return type**

In `frontend/src/api/client.ts`, update the `resolveENS` function:

```typescript
export async function resolveENS(name: string): Promise<ENSResponse> {
  return post<ENSResponse>('/resolve-ens', { name });
}
```

Add `ENSResponse` to the import from `'../types'`.

- [ ] **Step 3: Update AddressInput to support ENS names**

Replace `frontend/src/components/AddressInput.tsx`:

```tsx
import { useState, useMemo } from 'react';
import { resolveENS } from '../api/client';

interface AddressInputProps {
  onScan: (address: string) => void;
  loading: boolean;
  initialAddress?: string;
}

export default function AddressInput({ onScan, loading, initialAddress }: AddressInputProps) {
  const [localInput, setLocalInput] = useState('');
  const [resolving, setResolving] = useState(false);
  const [ensError, setEnsError] = useState('');
  const address = useMemo(() => localInput || initialAddress || '', [localInput, initialAddress]);

  const isValidAddress = /^0x[0-9a-fA-F]{40}$/.test(address);
  const isENSName = /^[a-zA-Z0-9-]+\.eth$/.test(address);
  const canSubmit = isValidAddress || isENSName;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setEnsError('');

    if (isValidAddress) {
      onScan(address);
      return;
    }

    if (isENSName) {
      setResolving(true);
      try {
        const resp = await resolveENS(address);
        onScan(resp.address);
      } catch (err) {
        setEnsError(err instanceof Error ? err.message : 'ENS 解析失敗');
      } finally {
        setResolving(false);
      }
    }
  };

  const isProcessing = loading || resolving;

  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      <div className="flex gap-3">
        <input
          type="text"
          value={address}
          onChange={(e) => {
            setLocalInput(e.target.value.trim());
            setEnsError('');
          }}
          placeholder="輸入 ETH 地址 (0x...) 或 ENS 名稱 (vitalik.eth)"
          className="flex-1 px-4 py-3 bg-gray-800 border border-gray-700 rounded-lg text-white font-mono text-sm placeholder-gray-500 focus:outline-none focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500 transition-colors"
        />
        <button
          type="submit"
          disabled={!canSubmit || isProcessing}
          className="px-6 py-3 bg-indigo-600 text-white rounded-lg font-medium text-sm hover:bg-indigo-500 disabled:opacity-40 disabled:cursor-not-allowed transition-colors cursor-pointer"
        >
          {resolving ? '解析 ENS...' : loading ? '掃描中...' : '掃描'}
        </button>
      </div>

      {address && !canSubmit && (
        <p className="text-red-400 text-sm">請輸入有效的 ETH 地址（0x 開頭，42 字元）或 ENS 名稱（如 vitalik.eth）</p>
      )}
      {ensError && (
        <p className="text-red-400 text-sm">{ensError}</p>
      )}
    </form>
  );
}
```

- [ ] **Step 4: Verify frontend compiles**

Run:
```bash
cd frontend && npx tsc --noEmit
```
Expected: clean output.

- [ ] **Step 5: Commit**

```bash
cd frontend
git add src/types/index.ts src/api/client.ts src/components/AddressInput.tsx
git commit -m "feat: add ENS name resolution to address input"
```

---

### Task 3: CSV Export Backend

**Files:**
- Create: `backend/service/csv.go`
- Modify: `backend/handler/scan.go`

- [ ] **Step 1: Create CSV service**

Create `backend/service/csv.go`:

```go
package service

import (
	"bytes"
	"encoding/csv"
	"eth-sweeper/model"
	"fmt"
)

type CSVService struct {
	etherscan *EtherscanClient
}

func NewCSVService(etherscan *EtherscanClient) *CSVService {
	return &CSVService{etherscan: etherscan}
}

// Export fetches all transactions for an address and returns CSV bytes.
func (s *CSVService) Export(address string, category string) ([]byte, error) {
	resp, err := s.etherscan.GetTransactions(address, "", 10000)
	if err != nil {
		return nil, fmt.Errorf("fetch transactions: %w", err)
	}

	txs := resp.Transactions
	if category != "" {
		filtered := make([]model.Transaction, 0)
		for _, tx := range txs {
			if tx.Category == category {
				filtered = append(filtered, tx)
			}
		}
		txs = filtered
	}

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	// Write header
	if err := w.Write([]string{
		"Hash", "From", "To", "Value", "Asset", "Category", "Block", "Timestamp",
	}); err != nil {
		return nil, fmt.Errorf("write csv header: %w", err)
	}

	// Write rows
	for _, tx := range txs {
		if err := w.Write([]string{
			tx.Hash, tx.From, tx.To, tx.Value, tx.Asset, tx.Category, tx.BlockNumber, tx.Timestamp,
		}); err != nil {
			return nil, fmt.Errorf("write csv row: %w", err)
		}
	}

	w.Flush()
	if err := w.Error(); err != nil {
		return nil, fmt.Errorf("flush csv: %w", err)
	}

	return buf.Bytes(), nil
}
```

- [ ] **Step 2: Update Handler and main.go for CSV**

Add `csv` field to Handler in `backend/handler/scan.go`:

```go
type Handler struct {
	etherscan *service.EtherscanClient
	graph     *service.GraphService
	ens       *service.ENSService
	csv       *service.CSVService
}

func NewHandler(etherscan *service.EtherscanClient, graph *service.GraphService, ens *service.ENSService, csv *service.CSVService) *Handler {
	return &Handler{
		etherscan: etherscan,
		graph:     graph,
		ens:       ens,
		csv:       csv,
	}
}
```

Replace the `ExportCSV` stub in `backend/handler/scan.go`:

```go
func (h *Handler) ExportCSV(c *gin.Context) {
	var req struct {
		Address  string `json:"address" binding:"required"`
		Category string `json:"category"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	req.Address = strings.ToLower(strings.TrimSpace(req.Address))
	if !isValidEthAddress(req.Address) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Ethereum address"})
		return
	}

	data, err := h.csv.Export(req.Address, req.Category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to export CSV: " + err.Error()})
		return
	}

	filename := fmt.Sprintf("eth-sweeper-%s.csv", req.Address[:10])
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Data(http.StatusOK, "text/csv", data)
}
```

Add `"fmt"` to imports in `backend/handler/scan.go` if not already present.

Update `backend/main.go` — add after `ensService`:
```go
csvService := service.NewCSVService(etherscanClient)
```

Update the Handler constructor:
```go
h := handler.NewHandler(etherscanClient, graphService, ensService, csvService)
```

- [ ] **Step 3: Verify backend compiles**

Run:
```bash
cd backend && go build ./... && go vet ./...
```
Expected: clean output.

- [ ] **Step 4: Commit**

```bash
cd backend
git add service/csv.go handler/scan.go main.go
git commit -m "feat: add CSV export for transaction records"
```

---

### Task 4: CSV Export Frontend

**Files:**
- Modify: `frontend/src/api/client.ts`
- Modify: `frontend/src/App.tsx`

- [ ] **Step 1: Update exportCSV in API client**

The existing `exportCSV` function in `frontend/src/api/client.ts` already returns a Blob. Update it to support the optional category filter:

```typescript
export async function exportCSV(address: string, category?: string): Promise<Blob> {
  const res = await fetch(`${BASE_URL}/export`, {
    method: 'POST',
    headers: headers(),
    body: JSON.stringify({ address, category: category || '' }),
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: 'Export failed' }));
    throw new Error(err.error || `HTTP ${res.status}`);
  }
  return res.blob();
}
```

- [ ] **Step 2: Add CSV export button to App.tsx**

In `frontend/src/App.tsx`:

1. Add `exportCSV` to imports from `'./api/client'`:
```typescript
import {
  scanAddress,
  getGraph,
  getUserMarks,
  setUserMark,
  getUserNames,
  setUserName,
  getUserHistory,
  addUserHistory,
  deleteAllUserMarks,
  exportCSV,
} from './api/client';
```

2. Add the export handler inside the `App` function, after `handleNodeClick`:
```typescript
const handleExportCSV = useCallback(async () => {
  if (!currentAddress) return;
  try {
    const blob = await exportCSV(currentAddress);
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `eth-sweeper-${currentAddress.slice(0, 10)}.csv`;
    a.click();
    URL.revokeObjectURL(url);
  } catch (err) {
    setError(err instanceof Error ? err.message : 'CSV 匯出失敗');
  }
}, [currentAddress]);
```

3. Add the export button next to the "顯示交易列表" button. Find the block:
```tsx
{transactions.length > 0 && (
  <button
    onClick={() => setPanelOpen(!panelOpen)}
```

Replace it with:
```tsx
{transactions.length > 0 && (
  <div className="flex items-center gap-2">
    <button
      onClick={() => setPanelOpen(!panelOpen)}
      className="flex items-center gap-1.5 px-3 py-1.5 text-sm bg-gray-800 text-gray-300 rounded-lg hover:bg-gray-700 border border-gray-700 transition-colors"
    >
      <span>{panelOpen ? '隱藏' : '顯示'}交易列表</span>
      <span className="text-xs text-gray-500">({transactions.length})</span>
    </button>
    <button
      onClick={handleExportCSV}
      className="flex items-center gap-1.5 px-3 py-1.5 text-sm bg-gray-800 text-gray-300 rounded-lg hover:bg-gray-700 border border-gray-700 transition-colors"
    >
      匯出 CSV
    </button>
  </div>
)}
```

Make sure the closing `)}` for the outer conditional stays intact.

- [ ] **Step 3: Verify frontend compiles**

Run:
```bash
cd frontend && npx tsc --noEmit
```
Expected: clean output.

- [ ] **Step 4: Commit**

```bash
cd frontend
git add src/api/client.ts src/App.tsx
git commit -m "feat: add CSV export button to UI"
```

---

### Task 5: Gas Analytics Backend

**Files:**
- Modify: `backend/model/types.go`
- Create: `backend/service/gas.go`
- Modify: `backend/service/etherscan.go`
- Modify: `backend/handler/scan.go`
- Modify: `backend/main.go`

- [ ] **Step 1: Add gas fields to EtherscanNormalTx and response types**

In `backend/model/types.go`:

1. Add `GasUsed` and `GasPrice` to `EtherscanNormalTx`:
```go
type EtherscanNormalTx struct {
	BlockNumber string `json:"blockNumber"`
	TimeStamp   string `json:"timeStamp"`
	Hash        string `json:"hash"`
	From        string `json:"from"`
	To          string `json:"to"`
	Value       string `json:"value"`
	IsError     string `json:"isError"`
	GasUsed     string `json:"gasUsed"`
	GasPrice    string `json:"gasPrice"`
}
```

2. Add gas analytics types at the end of the file:
```go
// Gas analytics types

type GasRequest struct {
	Address string `json:"address" binding:"required"`
}

type GasMonthly struct {
	Month    string `json:"month"`     // "2024-01"
	TxCount  int    `json:"tx_count"`
	GasUsed  string `json:"gas_used"`  // total gas units
	GasSpent string `json:"gas_spent"` // total ETH spent on gas
}

type GasAnalyticsResponse struct {
	TotalTxCount  int          `json:"total_tx_count"`
	TotalGasUsed  string       `json:"total_gas_used"`
	TotalGasSpent string       `json:"total_gas_spent"` // in ETH
	AvgGasPerTx   string       `json:"avg_gas_per_tx"`
	MaxGasTx      string       `json:"max_gas_tx"`      // hash of most expensive tx
	MaxGasSpent   string       `json:"max_gas_spent"`   // ETH spent on most expensive tx
	Monthly       []GasMonthly `json:"monthly"`
}
```

- [ ] **Step 2: Add fetchNormalTxRaw method to EtherscanClient**

In `backend/service/etherscan.go`, add a new method that returns the raw `EtherscanNormalTx` structs (with gas fields):

```go
func (c *EtherscanClient) FetchNormalTxRaw(address string, page, offset int) ([]model.EtherscanNormalTx, error) {
	resp, err := c.callAPI(map[string]string{
		"module":     "account",
		"action":     "txlist",
		"address":    address,
		"startblock": "0",
		"endblock":   "99999999",
		"page":       strconv.Itoa(page),
		"offset":     strconv.Itoa(offset),
		"sort":       "desc",
	})
	if err != nil {
		return nil, err
	}

	var txs []model.EtherscanNormalTx
	if err := json.Unmarshal(resp.Result, &txs); err != nil {
		return nil, fmt.Errorf("unmarshal normal txs: %w", err)
	}

	return txs, nil
}
```

- [ ] **Step 3: Create gas analytics service**

Create `backend/service/gas.go`:

```go
package service

import (
	"eth-sweeper/model"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"
)

type GasService struct {
	etherscan *EtherscanClient
}

func NewGasService(etherscan *EtherscanClient) *GasService {
	return &GasService{etherscan: etherscan}
}

func (s *GasService) Analyze(address string) (*model.GasAnalyticsResponse, error) {
	// Fetch up to 10000 normal transactions (these contain gas data)
	txs, err := s.etherscan.FetchNormalTxRaw(address, 1, 10000)
	if err != nil {
		return nil, fmt.Errorf("fetch transactions: %w", err)
	}

	// Filter to only outgoing transactions from this address (sender pays gas)
	address = strings.ToLower(address)
	var outgoing []model.EtherscanNormalTx
	for _, tx := range txs {
		if strings.ToLower(tx.From) == address {
			outgoing = append(outgoing, tx)
		}
	}

	if len(outgoing) == 0 {
		return &model.GasAnalyticsResponse{
			TotalTxCount:  0,
			TotalGasUsed:  "0",
			TotalGasSpent: "0",
			AvgGasPerTx:   "0",
			MaxGasTx:      "",
			MaxGasSpent:   "0",
			Monthly:       []model.GasMonthly{},
		}, nil
	}

	totalGasUsed := new(big.Int)
	totalGasSpentWei := new(big.Int)
	maxGasSpentWei := new(big.Int)
	maxGasTxHash := ""
	monthlyMap := make(map[string]*monthlyAccum)

	for _, tx := range outgoing {
		gasUsed := new(big.Int)
		gasUsed.SetString(tx.GasUsed, 10)

		gasPrice := new(big.Int)
		gasPrice.SetString(tx.GasPrice, 10)

		gasSpent := new(big.Int).Mul(gasUsed, gasPrice)

		totalGasUsed.Add(totalGasUsed, gasUsed)
		totalGasSpentWei.Add(totalGasSpentWei, gasSpent)

		if gasSpent.Cmp(maxGasSpentWei) > 0 {
			maxGasSpentWei.Set(gasSpent)
			maxGasTxHash = tx.Hash
		}

		// Monthly aggregation
		month := timestampToMonth(tx.TimeStamp)
		if month != "" {
			acc, ok := monthlyMap[month]
			if !ok {
				acc = &monthlyAccum{
					gasUsed:  new(big.Int),
					gasSpent: new(big.Int),
				}
				monthlyMap[month] = acc
			}
			acc.txCount++
			acc.gasUsed.Add(acc.gasUsed, gasUsed)
			acc.gasSpent.Add(acc.gasSpent, gasSpent)
		}
	}

	// Build monthly list sorted by month
	monthly := make([]model.GasMonthly, 0, len(monthlyMap))
	for month, acc := range monthlyMap {
		monthly = append(monthly, model.GasMonthly{
			Month:    month,
			TxCount:  acc.txCount,
			GasUsed:  acc.gasUsed.String(),
			GasSpent: weiToEth(acc.gasSpent.String()),
		})
	}
	sort.Slice(monthly, func(i, j int) bool {
		return monthly[i].Month < monthly[j].Month
	})

	// Compute average gas per tx
	avgGas := new(big.Int).Div(totalGasUsed, big.NewInt(int64(len(outgoing))))

	return &model.GasAnalyticsResponse{
		TotalTxCount:  len(outgoing),
		TotalGasUsed:  totalGasUsed.String(),
		TotalGasSpent: weiToEth(totalGasSpentWei.String()),
		AvgGasPerTx:   avgGas.String(),
		MaxGasTx:      maxGasTxHash,
		MaxGasSpent:   weiToEth(maxGasSpentWei.String()),
		Monthly:       monthly,
	}, nil
}

type monthlyAccum struct {
	txCount  int
	gasUsed  *big.Int
	gasSpent *big.Int
}

func timestampToMonth(ts string) string {
	unix := new(big.Int)
	unix.SetString(ts, 10)
	t := time.Unix(unix.Int64(), 0).UTC()
	return t.Format("2006-01")
}
```

Note: `weiToEth` is already defined in `etherscan.go` in the same package, so it's available here.

- [ ] **Step 4: Update Handler and main.go for gas analytics**

Add `gas` field to Handler in `backend/handler/scan.go`:

```go
type Handler struct {
	etherscan *service.EtherscanClient
	graph     *service.GraphService
	ens       *service.ENSService
	csv       *service.CSVService
	gas       *service.GasService
}

func NewHandler(etherscan *service.EtherscanClient, graph *service.GraphService, ens *service.ENSService, csv *service.CSVService, gas *service.GasService) *Handler {
	return &Handler{
		etherscan: etherscan,
		graph:     graph,
		ens:       ens,
		csv:       csv,
		gas:       gas,
	}
}
```

Replace the `GetGasAnalytics` stub:

```go
func (h *Handler) GetGasAnalytics(c *gin.Context) {
	var req model.GasRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	req.Address = strings.ToLower(strings.TrimSpace(req.Address))
	if !isValidEthAddress(req.Address) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Ethereum address"})
		return
	}

	resp, err := h.gas.Analyze(req.Address)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to analyze gas: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}
```

Update `backend/main.go` — add after `csvService`:
```go
gasService := service.NewGasService(etherscanClient)
```

Update the Handler constructor:
```go
h := handler.NewHandler(etherscanClient, graphService, ensService, csvService, gasService)
```

- [ ] **Step 5: Verify backend compiles**

Run:
```bash
cd backend && go build ./... && go vet ./...
```
Expected: clean output.

- [ ] **Step 6: Commit**

```bash
cd backend
git add service/gas.go service/etherscan.go model/types.go handler/scan.go main.go
git commit -m "feat: add gas spending analytics with monthly breakdown"
```

---

### Task 6: Gas Analytics Frontend

**Files:**
- Modify: `frontend/src/types/index.ts`
- Modify: `frontend/src/api/client.ts`
- Create: `frontend/src/components/GasAnalyticsCard.tsx`
- Modify: `frontend/src/App.tsx`

- [ ] **Step 1: Add gas analytics types**

In `frontend/src/types/index.ts`, add:

```typescript
export interface GasMonthly {
  month: string;
  tx_count: number;
  gas_used: string;
  gas_spent: string;
}

export interface GasAnalyticsResponse {
  total_tx_count: number;
  total_gas_used: string;
  total_gas_spent: string;
  avg_gas_per_tx: string;
  max_gas_tx: string;
  max_gas_spent: string;
  monthly: GasMonthly[];
}
```

- [ ] **Step 2: Update API client return type**

In `frontend/src/api/client.ts`, update the import to include `GasAnalyticsResponse`:

```typescript
import type {
  ScanRequest,
  ScanResponse,
  GraphRequest,
  GraphResponse,
  BalanceResponse,
  AuthResponse,
  UserMarksResponse,
  UserNamesResponse,
  UserHistoryResponse,
  ENSResponse,
  GasAnalyticsResponse,
} from '../types';
```

Update the function:
```typescript
export async function getGasAnalytics(address: string): Promise<GasAnalyticsResponse> {
  return post<GasAnalyticsResponse>('/gas-analytics', { address });
}
```

- [ ] **Step 3: Create GasAnalyticsCard component**

Create `frontend/src/components/GasAnalyticsCard.tsx`:

```tsx
import { useState, useEffect } from 'react';
import { BarChart, Bar, XAxis, YAxis, Tooltip, ResponsiveContainer } from 'recharts';
import { getGasAnalytics } from '../api/client';
import type { GasAnalyticsResponse } from '../types';

interface GasAnalyticsCardProps {
  address: string;
}

export default function GasAnalyticsCard({ address }: GasAnalyticsCardProps) {
  const [data, setData] = useState<GasAnalyticsResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    setLoading(true);
    setError('');
    setData(null);
    getGasAnalytics(address)
      .then(setData)
      .catch((err) => setError(err instanceof Error ? err.message : 'Failed to load gas analytics'))
      .finally(() => setLoading(false));
  }, [address]);

  if (loading) {
    return (
      <div className="bg-gray-900 rounded-xl p-6 border border-gray-800">
        <h3 className="text-sm font-medium text-gray-400 mb-3">Gas 花費分析</h3>
        <p className="text-gray-500 text-sm">載入中...</p>
      </div>
    );
  }

  if (error) {
    return (
      <div className="bg-gray-900 rounded-xl p-6 border border-gray-800">
        <h3 className="text-sm font-medium text-gray-400 mb-3">Gas 花費分析</h3>
        <p className="text-red-400 text-sm">{error}</p>
      </div>
    );
  }

  if (!data || data.total_tx_count === 0) {
    return (
      <div className="bg-gray-900 rounded-xl p-6 border border-gray-800">
        <h3 className="text-sm font-medium text-gray-400 mb-3">Gas 花費分析</h3>
        <p className="text-gray-500 text-sm">無發送交易紀錄</p>
      </div>
    );
  }

  const chartData = data.monthly.map((m) => ({
    month: m.month,
    gasSpent: parseFloat(m.gas_spent),
    txCount: m.tx_count,
  }));

  return (
    <div className="bg-gray-900 rounded-xl p-6 border border-gray-800 space-y-4">
      <h3 className="text-sm font-medium text-gray-400">Gas 花費分析</h3>

      {/* Summary stats */}
      <div className="grid grid-cols-2 sm:grid-cols-4 gap-3">
        <div className="bg-gray-800 rounded-lg p-3">
          <p className="text-xs text-gray-500">總交易數</p>
          <p className="text-lg font-semibold text-white">{data.total_tx_count}</p>
        </div>
        <div className="bg-gray-800 rounded-lg p-3">
          <p className="text-xs text-gray-500">總 Gas 花費</p>
          <p className="text-lg font-semibold text-white">{parseFloat(data.total_gas_spent).toFixed(4)} ETH</p>
        </div>
        <div className="bg-gray-800 rounded-lg p-3">
          <p className="text-xs text-gray-500">平均 Gas/筆</p>
          <p className="text-lg font-semibold text-white">{parseInt(data.avg_gas_per_tx).toLocaleString()}</p>
        </div>
        <div className="bg-gray-800 rounded-lg p-3">
          <p className="text-xs text-gray-500">最貴交易</p>
          <p className="text-sm font-semibold text-white">{parseFloat(data.max_gas_spent).toFixed(6)} ETH</p>
          {data.max_gas_tx && (
            <a
              href={`https://etherscan.io/tx/${data.max_gas_tx}`}
              target="_blank"
              rel="noopener noreferrer"
              className="text-xs text-indigo-400 hover:underline"
            >
              查看交易 ↗
            </a>
          )}
        </div>
      </div>

      {/* Monthly bar chart */}
      {chartData.length > 1 && (
        <div className="h-48">
          <ResponsiveContainer width="100%" height="100%">
            <BarChart data={chartData}>
              <XAxis
                dataKey="month"
                tick={{ fill: '#9ca3af', fontSize: 11 }}
                axisLine={{ stroke: '#374151' }}
                tickLine={false}
              />
              <YAxis
                tick={{ fill: '#9ca3af', fontSize: 11 }}
                axisLine={{ stroke: '#374151' }}
                tickLine={false}
                tickFormatter={(v: number) => `${v.toFixed(3)}`}
              />
              <Tooltip
                contentStyle={{ backgroundColor: '#1f2937', border: '1px solid #374151', borderRadius: '8px' }}
                labelStyle={{ color: '#9ca3af' }}
                formatter={(value: number) => [`${value.toFixed(6)} ETH`, 'Gas 花費']}
              />
              <Bar dataKey="gasSpent" fill="#6366f1" radius={[4, 4, 0, 0]} />
            </BarChart>
          </ResponsiveContainer>
        </div>
      )}
    </div>
  );
}
```

- [ ] **Step 4: Add GasAnalyticsCard to App.tsx**

In `frontend/src/App.tsx`:

1. Add the import:
```typescript
import GasAnalyticsCard from './components/GasAnalyticsCard';
```

2. Find the section with `BalanceCard` and charts grid. After the charts grid `</div>`, add:
```tsx
<GasAnalyticsCard address={currentAddress} />
```

The full block should look like:
```tsx
{currentAddress && !loading && hasResults && (
  <>
    <BalanceCard address={currentAddress} />
    <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
      <TransactionTimeline transactions={transactions} centerAddress={currentAddress} />
      <SankeyChart transactions={transactions} centerAddress={currentAddress} />
    </div>
    <GasAnalyticsCard address={currentAddress} />
  </>
)}
```

- [ ] **Step 5: Verify frontend compiles**

Run:
```bash
cd frontend && npx tsc --noEmit
```
Expected: clean output.

- [ ] **Step 6: Commit**

```bash
cd frontend
git add src/types/index.ts src/api/client.ts src/components/GasAnalyticsCard.tsx src/App.tsx
git commit -m "feat: add gas analytics card with monthly spending chart"
```

---

### Task 7: End-to-End Verification

- [ ] **Step 1: Verify backend compiles and passes vet**

Run:
```bash
cd backend && go build ./... && go vet ./...
```
Expected: clean output.

- [ ] **Step 2: Verify frontend compiles and builds**

Run:
```bash
cd frontend && npx tsc --noEmit && npx vite build
```
Expected: clean output, successful build.

- [ ] **Step 3: Verify all commits are on branch**

Run:
```bash
git log --oneline -10
```
Expected: 6 new commits for Phase 2 features.

- [ ] **Step 4: Verify API route consistency**

Check that `backend/main.go` routes match `frontend/src/api/client.ts` endpoints:
- `POST /api/resolve-ens` → `resolveENS(name)`
- `POST /api/export` → `exportCSV(address, category?)`
- `POST /api/gas-analytics` → `getGasAnalytics(address)`

- [ ] **Step 5: Verify type consistency**

Check that backend response types match frontend types:
- `model.ENSResponse` → `ENSResponse` in types/index.ts
- `model.GasAnalyticsResponse` → `GasAnalyticsResponse` in types/index.ts
- `model.GasMonthly` → `GasMonthly` in types/index.ts
