# CLAUDE.md

# ETH Sweeper

On-chain Ethereum address scanner and visualization tool.
Scan any ETH wallet address, list all transactions (ETH / Internal / ERC-20 / ERC-721),
and visualize upstream/downstream address relationships with an interactive graph.

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Backend | Go 1.25, Gin, Etherscan API V2 |
| Frontend | React 19, TypeScript, Vite, Tailwind CSS v4 |
| Database | MongoDB (planned) |
| Visualization | Cytoscape.js, Recharts, D3-Sankey |
| Auth | JWT (planned) |
| Deployment | Docker, docker-compose |

## Directory Structure

```
backend/
├── main.go              # Gin server, CORS, routes
├── handler/scan.go      # API handlers
├── service/
│   ├── etherscan.go     # Etherscan API + rate limiter + cache
│   ├── graph.go         # 單層圖建構
│   └── labels.go        # 60+ 已知地址標籤
├── model/types.go       # 資料結構
└── .env.sample

frontend/
├── src/App.tsx           # 主頁面 + 狀態管理
├── src/components/       # 10 個 UI 元件
├── src/api/client.ts     # 後端 API 呼叫
├── src/types/index.ts    # TypeScript 型別
└── vite.config.ts        # Proxy 設定 → :8080
```

---

## Architecture

### Backend 核心模組

**service/etherscan.go** — Etherscan API 封裝
- 滑動視窗 Rate Limiter：1.1 秒內最多 3 次呼叫
- 自動 Retry：rate limit 錯誤等 1.5 秒重試，最多 3 次
- 記憶體快取：sync.Map 快取交易資料和合約檢查結果
- 支援 4 種交易類型：external、internal、erc20、erc721
- 合約檢測：eth_getCode 判斷 EOA vs 合約

**service/graph.go** — 單層圖建構
- 取得中心地址的所有交易，聚合為節點和邊
- 邊的 value 和 tx_count 聚合同方向交易
- 每個節點檢查合約狀態和已知標籤

**service/labels.go** — 已知地址標籤
- 內建 60+ 個已知地址（交易所、跨鏈橋）
- 涵蓋：Binance、Coinbase、Kraken、OKX、Bybit 等
- 跨鏈橋：Wormhole、Stargate、Across、Hop 等

### API Endpoints

| Method | Path | Status | 說明 |
|--------|------|--------|------|
| POST | /api/scan | ✅ 已實作 | 掃描地址交易紀錄（分頁） |
| POST | /api/graph | ✅ 已實作 | 一層關係圖資料 |
| POST | /api/balance | ✅ 已實作 | ETH 餘額 + 代幣持倉 |
| POST | /api/resolve-ens | 🔲 stub | ENS 名稱解析 |
| POST | /api/export | 🔲 stub | CSV 匯出 |
| POST | /api/gas-analytics | 🔲 stub | Gas 花費分析 |
| POST | /api/token-approvals | 🔲 stub | ERC-20 授權追蹤 |
| POST | /api/risk-score | 🔲 stub | 風險評分 |
| POST | /api/contract-decode | 🔲 stub | 合約函式解碼 |

### Frontend 核心元件

| 元件 | 功能 |
|------|------|
| App.tsx | 主頁面、狀態管理、URL 歷史、localStorage 持久化 |
| AddressInput | 地址輸入 + 驗證 |
| GraphView | Cytoscape.js 互動式關係圖（force-directed layout） |
| TransactionPanel | 右側滑出交易列表，支援類型/對手方篩選 |
| TransactionTimeline | Recharts 每日交易長條圖 |
| SankeyChart | D3-Sankey 資金流向圖 |
| BalanceCard | ETH 餘額 + 代幣持倉卡片 |
| NodeContextMenu | 右鍵選單（標記/命名/篩選/Etherscan 連結） |
| MarkedAddresses | 已標記地址面板 |
| SearchHistory | 最近搜尋紀錄 |

### Frontend 狀態持久化（localStorage）

| Key | 內容 |
|-----|------|
| eth-sweeper-history | 搜尋紀錄（max 10） |
| eth-sweeper-marks | 標記的地址 |
| eth-sweeper-names | 自訂地址名稱 |

---

## Development Standards

### 語言與命名

**Go (Backend)**
- 變數/函式：camelCase
- 匯出名稱：PascalCase
- 檔名：snake_case.go
- 錯誤處理：永遠檢查 error，不使用 _ 忽略。用 fmt.Errorf("context: %w", err) 包裝錯誤
- 不使用 panic，除了程式啟動階段的不可恢復錯誤

**TypeScript (Frontend)**
- 變數/函式：camelCase
- 元件/型別/介面：PascalCase
- 檔名：元件用 PascalCase.tsx，其餘用 camelCase.ts
- 禁止 any，必須明確定義型別
- 優先使用 interface 而非 type，除非需要 union/intersection

### 錯誤處理模式

**Backend**
- Handler 層：統一回傳 JSON 錯誤格式 `{ "error": "message" }`，搭配正確 HTTP status code
- Service 層：回傳 error，不直接寫 response
- 外部 API 呼叫：必須有 timeout、retry、錯誤日誌

**Frontend**
- API 呼叫：統一用 try/catch，失敗時顯示 user-friendly 錯誤訊息
- 不使用 console.log 在 production code，用 console.error 處理錯誤
- Loading 和 error state 必須在 UI 上有對應呈現

### Git Workflow

- Branch 命名：`feat/描述`、`fix/描述`、`chore/描述`
- Commit message 格式：`type: 簡短描述`
  - type: feat, fix, refactor, test, chore, docs
  - 範例：`feat: add ENS resolution endpoint`
- 每個功能一個 branch，完成後 merge 回 main
- 不直接 push 到 main

### Code Quality

- Backend：提交前跑 `go vet ./...` 和 `golangci-lint run`
- Frontend：提交前跑 `npm run lint` 和 `npm run format:check`
- 不允許 lint 警告殘留

---

## Testing Strategy

### Backend 測試

**單元測試**
- 測試框架：Go 標準 testing package
- 檔案命名：`xxx_test.go` 放在同一個 package
- 覆蓋率目標：service 層 ≥ 80%，handler 層 ≥ 70%
- 必須測試的核心邏輯：
  - Rate limiter 滑動視窗行為
  - Graph 聚合邏輯（節點合併、邊的方向和數值加總）
  - Balance 計算（Wei → ETH 轉換、精度處理）
  - Labels 查詢（已知地址命中/未命中）
  - 錯誤處理路徑（API 失敗、timeout、rate limit）

**整合測試**
- 每個 API endpoint 至少一個成功和一個失敗的測試案例
- 使用 httptest.NewRecorder 測試 handler
- 外部 API（Etherscan）用 mock/stub，不在測試中打真實 API

**執行方式**
```bash
cd backend && go test ./... -v -cover
```

### Frontend 測試

**元件測試**
- 測試框架：Vitest + React Testing Library
- 每個元件至少測試：渲染、使用者互動、edge case
- 必須測試的元件：
  - AddressInput：驗證合法/非法地址、提交行為
  - GraphView：節點渲染、點擊事件
  - TransactionPanel：篩選邏輯、空狀態
  - BalanceCard：數值格式化、零餘額處理

**E2E 測試**
- 測試框架：Playwright
- 核心流程：輸入地址 → 看到交易列表 → 看到關係圖 → 右鍵操作
- 至少覆蓋一個完整的 happy path

**執行方式**
```bash
cd frontend && npm run test        # 單元 + 元件測試
cd frontend && npm run test:e2e    # E2E 測試
```

---

## Development Roadmap

依賴順序由上往下，每個功能完成後才進入下一個。

### Phase 1: 資料持久化基礎
| # | 功能 | 說明 | 優先級 |
|---|------|------|--------|
| 1 | MongoDB 整合 | 連線設定、Collection 設計（users, marks, names, history, labels） | P0 |
| 2 | JWT Auth | 註冊/登入、token 中介層、密碼 bcrypt 雜湊 | P0 |
| 3 | 用戶資料持久化 | 標記/命名/歷史從 localStorage 遷移到後端，前端保留 localStorage 做離線快取 | P0 |

### Phase 2: 資料增強
| # | 功能 | 說明 | 優先級 |
|---|------|------|--------|
| 4 | ENS Resolution | vitalik.eth → 0xd8da...，整合 ENS 合約或第三方 API | P1 |
| 5 | CSV Export | 交易紀錄匯出，支援篩選條件 | P1 |
| 6 | Gas Analytics | Gas 花費趨勢、月度breakdown、高 gas 交易標記 | P1 |

### Phase 3: 進階分析
| # | 功能 | 說明 | 優先級 |
|---|------|------|--------|
| 7 | Token Approvals | ERC-20 授權追蹤、無限授權風險偵測 | P2 |
| 8 | Contract Decode | 4byte.directory 整合，解碼函式簽名 | P2 |
| 9 | Risk Score | 0-100 風險評分，mixer/fraud 地址偵測 | P2 |

### Phase 4: 擴展
| # | 功能 | 說明 | 優先級 |
|---|------|------|--------|
| 10 | Multi-Chain | 支援 Polygon、Arbitrum、Optimism、Base | P3 |
| 11 | WebSocket | 即時 pending 交易監控 | P3 |
| 12 | Cloud Deployment | CI/CD pipeline + 雲端部署 | P3 |

---

## Security

- `.env` 檔案不可 commit，已加入 .gitignore
- API key 只透過環境變數注入，不硬編碼
- 所有使用者輸入（地址、頁碼）在 handler 層驗證格式後才傳入 service
- CORS 只允許明確指定的 origin（開發環境 localhost:5173，生產環境指定域名）
- 未來 JWT 實作時：token 過期時間 ≤ 24h，refresh token 機制，密碼用 bcrypt hash

## Environment Setup

1. 註冊 [Etherscan](https://etherscan.io/register) 取得免費 API Key
2. 複製 `backend/.env.sample` 為 `backend/.env`，填入 API Key
3. 啟動後端：`cd backend && go run main.go`（port 8080）
4. 啟動前端：`cd frontend && npm install && npm run dev`（port 5173）
5. 開啟 http://localhost:5173

### Docker
```bash
docker compose up --build
# Backend: :8080, Frontend: :3000
```

### Linting
```bash
# Backend
cd backend && go vet ./... && golangci-lint run

# Frontend
cd frontend && npm run lint && npm run format:check
```

## Skill routing

When the user's request matches an available skill, ALWAYS invoke it using the Skill
tool as your FIRST action. Do NOT answer directly, do NOT use other tools first.
The skill has specialized workflows that produce better results than ad-hoc answers.

Key routing rules:
- Product ideas, "is this worth building", brainstorming → invoke office-hours
- Bugs, errors, "why is this broken", 500 errors → invoke investigate
- Ship, deploy, push, create PR → invoke ship
- QA, test the site, find bugs → invoke qa
- Code review, check my diff → invoke review
- Update docs after shipping → invoke document-release
- Weekly retro → invoke retro
- Design system, brand → invoke design-consultation
- Visual audit, design polish → invoke design-review
- Architecture review → invoke plan-eng-review
- Save progress, checkpoint, resume → invoke checkpoint
- Code quality, health check → invoke health
