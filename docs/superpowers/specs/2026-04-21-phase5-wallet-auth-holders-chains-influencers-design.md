# Phase 5: Wallet Auth, Top Holders, Chain Expansion, Influencer Tracker

## Overview

Four features that enhance ETH Sweeper's usability and scope:
1. MetaMask wallet login (replace email auth)
2. Token top holders ranking
3. More chains + tab bar UI
4. Crypto influencer on-chain tracker

---

## Feature 1: MetaMask Wallet Login

### Problem
Current auth requires email + password registration, which is unnecessary friction for a Web3 tool.

### Solution
Replace email/password auth with MetaMask signature-based authentication (EIP-191 personal_sign).

### Auth Flow
1. Frontend calls `window.ethereum.request({ method: 'eth_requestAccounts' })` to get wallet address
2. Frontend calls `GET /api/auth/nonce?address=0x...` — backend creates/returns a random nonce for that address
3. Frontend calls `personal_sign` on the message: `"Sign in to ETH Sweeper\nNonce: {nonce}"`
4. Frontend calls `POST /api/auth/verify { address, signature }` — backend recovers signer via ecrecover, verifies it matches the address, issues JWT
5. JWT payload contains `wallet_address` instead of `user_id`

### Backend Changes
- **User model:** Replace `email`/`password` fields with `wallet_address` (string, unique) and `nonce` (string). Keep `created_at`.
- **Auth service:** Remove bcrypt. Add `go-ethereum/crypto` for ecrecover. New methods: `GetOrCreateNonce(address)`, `VerifySignature(address, signature)`.
- **Routes:** Replace `POST /auth/register` and `POST /auth/login` with `GET /auth/nonce?address=` and `POST /auth/verify`.
- **Middleware:** JWT `user_id` claim becomes `wallet_address`.
- **User data (marks, names, history):** `user_id` field in MongoDB changes to `wallet_address`.
- **MongoDB indexes:** Replace unique email index with unique wallet_address index.

### Frontend Changes
- **AuthModal.tsx:** Replace email/password form with "Connect Wallet" button. Flow: connect → sign → done.
- **AuthContext:** `user` object has `wallet_address` instead of `email`. Display truncated address (0x1234...abcd).
- **API client:** Replace `register`/`login` with `getNonce`/`verifySignature`.

### Dependencies
- Backend: `github.com/ethereum/go-ethereum/crypto` (for ecrecover)
- Frontend: Uses `window.ethereum` (MetaMask injected provider), no npm package needed

---

## Feature 2: Token Top Holders Ranking

### Problem
Users want to see which addresses hold the most of a specific token on a given chain.

### Solution
New endpoint that fetches token transfer events via Etherscan `tokentx` API, aggregates net balance per address (to += value, from -= value), and returns sorted top 50.

### Backend
- **`service/holders.go`:** `HoldersService` with method `GetTopHolders(tokenAddress, chain) -> TopHoldersResponse`
  - Calls `tokentx` with the token contract address (page 1-5, offset 1000 each to get up to 5000 transfers)
  - Aggregates: for each transfer, `balances[to] += value`, `balances[from] -= value`
  - Filters out addresses with balance <= 0
  - Sorts descending by balance, returns top 50
  - Includes token metadata (name, symbol, decimals) from the first transfer record
- **Model types:**
  ```
  TopHoldersRequest { token_address, chain }
  HolderEntry { address, balance, percentage (of total supply if calculable) }
  TopHoldersResponse { token_address, token_name, token_symbol, holders []HolderEntry, total_transfers_analyzed int }
  ```
- **Route:** `POST /api/top-holders`
- **Chain-aware:** Uses ClientFactory to get chain-specific Etherscan client

### Frontend
- **`TopHoldersCard.tsx`:** Collapsible card on the main page
  - Input field for token contract address (0x...)
  - "查詢" button to trigger search
  - Results: table with rank, address (truncated, clickable to scan), balance, percentage
  - Loading and empty states
  - Uses selected chain from ChainSelector

### Limitations
- Based on transfer history analysis, not real-time on-chain balanceOf calls
- Accuracy depends on how many transfers we can fetch (max ~5000 per query)
- Displayed as "estimated" holdings

---

## Feature 3: Chain Expansion + Tab Bar UI

### New Chains (4 additional)
| Name | Chain ID | Native Token | Explorer |
|------|----------|-------------|----------|
| BSC | 56 | BNB | bscscan.com |
| Avalanche | 43114 | AVAX | snowscan.xyz |
| Fantom | 250 | FTM | ftmscan.com |
| Cronos | 25 | CRO | cronoscan.com |

Total: 9 chains (existing 5 + 4 new). All supported by Etherscan V2 API with the same API key.

### Backend Changes
- **`service/chain.go`:** Add 4 new entries to `supportedChains` slice. Update test to expect 9.

### Frontend UI Change
- **Replace ChainSelector dropdown with horizontal tab bar:**
  - Fixed position below header, above AddressInput
  - Each tab: chain icon + short name (e.g., "Ξ ETH", "⬡ Polygon", "◆ Arb")
  - Selected tab has indigo bottom border + highlighted text
  - Horizontally scrollable on mobile (overflow-x-auto)
  - Compact design: tabs are small pills/chips, not full-width tabs

### Chain Icons
```
ethereum: Ξ, polygon: ⬡, arbitrum: ◆, optimism: ⊕, base: ◉,
bsc: ◈, avalanche: △, fantom: ◇, cronos: ⬠
```

---

## Feature 4: Influencer On-Chain Tracker

### Problem
Users want quick access to monitor what major crypto figures are doing on-chain and on social media.

### Solution
Built-in list of crypto influencers with their known wallet addresses and X profile links. Users can one-click scan their wallets or visit their X profiles.

### Built-in Influencer List
| Name | Wallets | X URL | Description |
|------|---------|-------|-------------|
| Vitalik Buterin | 0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045 | x.com/VitalikButerin | Ethereum co-founder |
| CZ (Binance) | 0xF977814e90dA44bFA03b6295A0616a897441aceC | x.com/caborracho | Binance founder |
| Justin Sun | 0x3DdfA8eC3052539b6C9549F12cEA2C295cfF5296 | x.com/justinsuntron | TRON founder |
| Trump (WLFI) | 0x5a52E96BAcdaBb82fd05763E25335261B270Efcb | x.com/realDonaldTrump | World Liberty Financial |
| Elon Musk | (no known ETH wallet) | x.com/elonmusk | Tesla/SpaceX CEO |
| Binance | 0x28C6c06298d514Db089934071355E5743bf21d60 | x.com/binance | Binance Hot Wallet |
| Wintermute | 0x0000000000000000000000000000000000000000 | x.com/wintermute_t | Market maker |

Note: Wallet addresses will be verified from public sources (Etherscan labels, Arkham, etc.) before implementation.

### Backend
- **`service/influencers.go`:** Static list of influencers. `GetInfluencers()` returns all, with optional chain filter (some wallets are chain-specific).
- **Model types:**
  ```
  Influencer { name, description, wallets []InfluencerWallet, x_url }
  InfluencerWallet { address, chain, label }
  InfluencersResponse { influencers []Influencer }
  ```
- **Route:** `GET /api/influencers`

### Frontend
- **`InfluencerPanel.tsx`:** Horizontal scrollable card row on the home page, below the search bar, before results.
  - Each card: name, short description, chain badges for available wallets
  - "掃描錢包" button → calls `onScan(address)` to trigger main scan flow
  - X icon link → opens X profile in new tab
  - If influencer has no wallet for current chain, scan button is disabled with tooltip
  - Compact: ~120px wide cards, horizontal scroll

---

## Scope & Order

These 4 features are independent and can be implemented in any order. Recommended:
1. Feature 3 (Chain expansion + tab bar) — smallest, touches existing code
2. Feature 1 (MetaMask auth) — replaces existing auth, should be done before adding more features that depend on auth
3. Feature 4 (Influencers) — new standalone feature, no dependencies
4. Feature 2 (Top holders) — new standalone feature, no dependencies
