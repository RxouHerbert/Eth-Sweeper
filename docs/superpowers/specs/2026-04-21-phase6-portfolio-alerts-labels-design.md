# Phase 6: Portfolio Dashboard, Transaction Alerts, Address Labels Crowdsourcing

## Overview

Three features that enhance ETH Sweeper's utility for power users:
1. Multi-address portfolio dashboard with USD values
2. Transaction alerts with in-app toasts + browser push notifications
3. Address labels crowdsourcing with admin review

---

## Feature 1: Multi-Address Portfolio Dashboard

### Problem
Users want to see their total holdings across multiple wallets and all 9 chains in one view.

### Solution
A portfolio section where authenticated users can add multiple wallet addresses. For each address, fetch ETH balance + token balances across all chains. Aggregate into a summary with USD values via CoinGecko free API.

### Backend

**`service/price.go`** — Price fetching with cache
- `PriceService` with method `GetPrices(symbols []string) -> map[string]float64`
- Calls CoinGecko `GET /api/v3/simple/price?ids=ethereum,matic-network,...&vs_currencies=usd`
- In-memory cache (`sync.Map`) with 60s TTL to respect rate limits (10-30 req/min on free tier)
- Maps chain native tokens to CoinGecko IDs: `{"ETH": "ethereum", "MATIC": "matic-network", "BNB": "binancecoin", "AVAX": "avalanche-2", "FTM": "fantom", "CRO": "crypto-com-chain"}`

**`service/portfolio.go`** — Portfolio aggregation
- `PortfolioService` with method `GetPortfolio(addresses []string) -> PortfolioResponse`
- For each address, calls `GetBalance` on each chain's EtherscanClient via ClientFactory
- Parallelizes per-chain calls using goroutines + sync.WaitGroup
- Multiplies balances by USD prices from PriceService
- Returns per-address-per-chain breakdown + total

**Model types:**
```
PortfolioRequest { addresses []string }
PortfolioEntry { address, chain, eth_balance, tokens []TokenBalance, usd_value float64 }
PortfolioResponse { entries []PortfolioEntry, total_usd_value float64 }
```

**Route:** `POST /api/portfolio`

**User saved addresses** — MongoDB collection `portfolio_addresses`:
```
{ wallet_address, address, label, created_at }
```
- Compound unique index on `{wallet_address, address}`
- Max 20 addresses per user

**Routes:**
- `GET /api/user/portfolio-addresses` (authenticated) — list saved addresses
- `POST /api/user/portfolio-addresses` (authenticated) — add address `{ address, label }`
- `DELETE /api/user/portfolio-addresses` (authenticated) — remove address `{ address }`

### Frontend

**`PortfolioDashboard.tsx`** — Collapsible section on home page, visible when authenticated.
- Top: summary card showing total USD value across all addresses/chains
- Input to add new address (with optional label), list of tracked addresses with remove button
- Per-address row: expandable, shows per-chain balances
- Pie chart (Recharts PieChart) breakdown by chain
- "All Chains" view by default, can filter by selected chain from ChainSelector
- Loading skeleton while fetching

### Dependencies
- Backend: No new Go packages. CoinGecko free API (no key required).
- Frontend: Uses existing Recharts.

---

## Feature 2: Transaction Alerts with Browser Push

### Problem
Users want to know when new transactions happen on monitored addresses, even when the tab is in the background.

### Solution
Build on existing WebSocket infrastructure. Add in-app toast notifications + browser Push Notifications via service worker. No push server needed — service worker receives messages from the main thread.

### Backend Changes
- Add `count` field to WebSocket `tx_update` payload: `{ address, chain, transactions, count }` — number of new transactions in this update.
- No new endpoints needed. Existing 15s polling + WebSocket push is the transport.

### Frontend — In-App Notifications

**`components/NotificationToast.tsx`** — Toast notification component
- Fixed position top-right, stacked (max 5 visible)
- Each toast: chain icon + "N new tx on 0x1234...abcd"
- Auto-dismiss after 5 seconds
- Click on toast: calls `onNavigate(address)` to scan that address
- Slide-in animation

**`hooks/useNotifications.ts`** — Notification manager hook
- Maintains notification queue (array of `{ id, address, chain, count, timestamp }`)
- Provides `addNotification(update)`, `dismissNotification(id)`, `clearAll()`
- Auto-removes expired notifications (>5s)
- Connects to existing `useWebSocket` via `onNewTransactions` callback

### Frontend — Browser Push Notifications

**`public/sw.js`** — Service worker
- Listens for `message` events from main thread
- When receives `{ type: 'tx_notification', address, chain, count }`, calls `self.registration.showNotification()`
- Notification title: "ETH Sweeper", body: "{count} new tx on {truncatedAddress}"
- `notificationclick` handler: focuses existing tab or opens app URL

**`hooks/useNotifications.ts`** additions:
- `requestPermission()` — calls `Notification.requestPermission()`
- `registerServiceWorker()` — registers `/sw.js`
- When page is hidden (`document.hidden === true`), posts message to service worker instead of showing toast
- When page is visible, shows in-app toast only (no browser notification)

**UI integration:**
- In `LiveTransactions.tsx`, add a toggle: "Desktop notifications" with on/off state
- When toggled on: request permission, register service worker
- Toggle state persisted in localStorage `eth-sweeper-push-enabled`

### Flow
1. User starts monitoring (existing LiveTransactions toggle)
2. Optionally enables desktop notifications (requests permission)
3. WebSocket receives `tx_update`:
   - Page visible → in-app toast
   - Page hidden + push enabled → browser notification via service worker
4. Click browser notification → focus tab

---

## Feature 3: Address Labels Crowdsourcing

### Problem
The app has 60+ hardcoded labels in `service/labels.go`. Users encounter many unlabeled addresses and could help identify them.

### Solution
Authenticated users submit labels for addresses. Submissions go to a pending queue. Admin approves/rejects via API. Approved labels merge with built-in labels.

### Backend

**MongoDB collection `labels`:**
```
{
  _id: ObjectID,
  address: string (lowercase),
  name: string,
  tag: string ("exchange"|"bridge"|"defi"|"nft"|"other"),
  submitted_by: string (wallet_address),
  status: string ("pending"|"approved"|"rejected"),
  reviewed_by: string (wallet_address, optional),
  created_at: string (RFC3339),
  reviewed_at: string (RFC3339, optional)
}
```
- Index on `{address, status}`
- Index on `{status}` for admin queries

**`service/crowd_labels.go`:**
- `SubmitLabel(walletAddress, address, name, tag) error` — validates inputs, inserts with status "pending"
- `GetApprovedLabels(address) (*CrowdLabel, error)` — returns first approved label for an address
- `GetPendingLabels(page, pageSize) ([]CrowdLabel, int, error)` — returns pending submissions with count
- `ReviewLabel(adminWallet, labelID, status) error` — sets status to "approved" or "rejected", records reviewer

**Admin middleware:**
- New middleware `AdminAuth` — reads `ADMIN_WALLETS` env var (comma-separated addresses), checks if `wallet_address` from JWT context is in the list
- Applied only to admin routes

**Label resolution (integration with labels.go):**
- Modify existing `GetLabel(address)` function:
  1. Check built-in map first (existing behavior)
  2. If no match, call `GetApprovedLabels(address)` from crowd_labels service
  3. Built-in labels always take priority
- This requires `GetLabel` to accept a `CrowdLabelsService` parameter, or use a combined `LabelResolver` that wraps both sources.

**Routes:**
- `POST /api/labels/submit` (authenticated) — `{ address, name, tag }`
- `GET /api/labels/pending?page=1&page_size=20` (admin) — list pending
- `POST /api/labels/review` (admin) — `{ label_id, status }`

**Model types:**
```
SubmitLabelRequest { address, name, tag }
CrowdLabel { id, address, name, tag, submitted_by, status, created_at }
PendingLabelsResponse { labels []CrowdLabel, total int }
ReviewLabelRequest { label_id, status }
```

### Frontend

**Submit UI — in NodeContextMenu:**
- Add "Submit Label" option to existing right-click context menu on graph nodes
- Opens a small inline form: name input + tag dropdown (Exchange, Bridge, DeFi, NFT, Other)
- Submit button calls `POST /api/labels/submit`
- Success: toast "Label submitted for review"
- Only shown when user is authenticated

**Admin badge (optional):**
- For admin users, show pending count in the header area
- No dedicated admin page for now — admin can use API directly or we add a simple list later

### Dependencies
- Backend: No new packages
- Frontend: No new packages
- Env var: `ADMIN_WALLETS` (comma-separated addresses)

---

## Scope & Order

Recommended implementation order:
1. Feature 2 (Transaction Alerts) — smallest, extends existing WebSocket code
2. Feature 3 (Address Labels) — standalone, no external API dependency
3. Feature 1 (Portfolio Dashboard) — largest, depends on CoinGecko API + new collection
