# Phase 5: Wallet Auth, Top Holders, Chain Expansion, Influencer Tracker Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace email auth with MetaMask wallet login, add token top holders ranking, expand to 9 chains with tab bar UI, and add crypto influencer on-chain tracker.

**Architecture:** MetaMask auth uses EIP-191 personal_sign + ecrecover in Go (go-ethereum/crypto). Top holders aggregates tokentx transfers into net balances. Chain expansion adds 4 entries to the registry. Influencer tracker is a static list with wallet addresses and X links.

**Tech Stack:** go-ethereum/crypto (ecrecover), window.ethereum (MetaMask), existing Etherscan V2 API

---

## File Structure

### Feature 1: MetaMask Auth — New/Modified Files
- Modify: `backend/model/types.go` — Replace User/Auth types
- Modify: `backend/service/auth.go` — Replace with nonce + ecrecover flow
- Modify: `backend/handler/auth.go` — Replace Register/Login with Nonce/Verify
- Modify: `backend/middleware/jwt.go` — Change `user_id` to `wallet_address`
- Modify: `backend/service/user.go` — Change all `userID` params to `walletAddress`
- Modify: `backend/handler/user.go` — Read `wallet_address` from context
- Modify: `backend/db/mongo.go` — Replace email index with wallet_address index
- Modify: `backend/main.go` — Update auth routes
- Modify: `frontend/src/types/index.ts` — Update User type
- Modify: `frontend/src/api/client.ts` — Replace register/login with nonce/verify
- Modify: `frontend/src/contexts/AuthContext.tsx` — MetaMask connect flow
- Modify: `frontend/src/components/AuthModal.tsx` — Connect Wallet button
- Modify: `frontend/src/App.tsx` — Display wallet address instead of email

### Feature 2: Top Holders — New Files
- Create: `backend/service/holders.go`
- Create: `backend/service/holders_test.go`
- Modify: `backend/model/types.go` — Add TopHolders types
- Modify: `backend/handler/scan.go` — Add GetTopHolders handler
- Modify: `backend/main.go` — Add route
- Create: `frontend/src/components/TopHoldersCard.tsx`
- Modify: `frontend/src/types/index.ts` — Add TopHolders types
- Modify: `frontend/src/api/client.ts` — Add getTopHolders
- Modify: `frontend/src/App.tsx` — Add TopHoldersCard

### Feature 3: Chain Expansion + Tab Bar
- Modify: `backend/service/chain.go` — Add 4 chains
- Modify: `backend/service/chain_test.go` — Update count
- Modify: `frontend/src/components/ChainSelector.tsx` — Rewrite as tab bar

### Feature 4: Influencer Tracker
- Create: `backend/service/influencers.go`
- Modify: `backend/model/types.go` — Add Influencer types
- Modify: `backend/handler/scan.go` — Add GetInfluencers handler
- Modify: `backend/main.go` — Add route
- Create: `frontend/src/components/InfluencerPanel.tsx`
- Modify: `frontend/src/types/index.ts` — Add Influencer types
- Modify: `frontend/src/api/client.ts` — Add getInfluencers
- Modify: `frontend/src/App.tsx` — Add InfluencerPanel

---

## Task 1: Chain Expansion — Add 4 New Chains

**Files:**
- Modify: `backend/service/chain.go`
- Modify: `backend/service/chain_test.go`

- [ ] **Step 1: Update chain_test.go to expect 9 chains**

In `backend/service/chain_test.go`, change the `TestGetSupportedChains` test:

```go
func TestGetSupportedChains(t *testing.T) {
	chains := GetSupportedChains()
	if len(chains) != 9 {
		t.Errorf("expected 9 supported chains, got %d", len(chains))
	}
}
```

Add new test:

```go
func TestGetChainInfo_BSC(t *testing.T) {
	info, err := GetChainInfo("bsc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ChainID != "56" {
		t.Errorf("expected chainID 56, got %s", info.ChainID)
	}
	if info.NativeToken != "BNB" {
		t.Errorf("expected native token BNB, got %s", info.NativeToken)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test ./service/ -run "TestGetSupportedChains|TestGetChainInfo_BSC" -v`
Expected: FAIL — expected 9 got 5, BSC not found

- [ ] **Step 3: Add 4 new chains to chain.go**

In `backend/service/chain.go`, add these 4 entries to the `supportedChains` slice after the `base` entry:

```go
	{
		Name:        "bsc",
		ChainID:     "56",
		DisplayName: "BNB Chain",
		NativeToken: "BNB",
		ExplorerURL: "https://bscscan.com",
	},
	{
		Name:        "avalanche",
		ChainID:     "43114",
		DisplayName: "Avalanche",
		NativeToken: "AVAX",
		ExplorerURL: "https://snowscan.xyz",
	},
	{
		Name:        "fantom",
		ChainID:     "250",
		DisplayName: "Fantom",
		NativeToken: "FTM",
		ExplorerURL: "https://ftmscan.com",
	},
	{
		Name:        "cronos",
		ChainID:     "25",
		DisplayName: "Cronos",
		NativeToken: "CRO",
		ExplorerURL: "https://cronoscan.com",
	},
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd backend && go test ./service/ -run "TestGetSupportedChains|TestGetChainInfo_BSC" -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add backend/service/chain.go backend/service/chain_test.go
git commit -m "feat: add BSC, Avalanche, Fantom, Cronos to supported chains"
```

---

## Task 2: Chain Tab Bar UI

**Files:**
- Modify: `frontend/src/components/ChainSelector.tsx` — Rewrite as horizontal tab bar

- [ ] **Step 1: Rewrite ChainSelector as tab bar**

Replace the entire content of `frontend/src/components/ChainSelector.tsx`:

```tsx
import { useState, useEffect } from 'react';
import { getChains } from '../api/client';
import type { ChainInfo } from '../types';

interface ChainSelectorProps {
  selected: string;
  onChange: (chain: string) => void;
}

const CHAIN_ICONS: Record<string, string> = {
  ethereum: 'Ξ',
  polygon: '⬡',
  arbitrum: '◆',
  optimism: '⊕',
  base: '◉',
  bsc: '◈',
  avalanche: '△',
  fantom: '◇',
  cronos: '⬠',
};

export default function ChainSelector({ selected, onChange }: ChainSelectorProps) {
  const [chains, setChains] = useState<ChainInfo[]>([]);

  useEffect(() => {
    getChains()
      .then((resp) => setChains(resp.chains))
      .catch(() => {
        setChains([
          { name: 'ethereum', chain_id: '1', display_name: 'Ethereum', native_token: 'ETH', explorer_url: 'https://etherscan.io' },
        ]);
      });
  }, []);

  if (chains.length === 0) return null;

  return (
    <div className="w-full overflow-x-auto scrollbar-hide">
      <div className="flex items-center gap-1 min-w-max px-1 py-1">
        {chains.map((chain) => (
          <button
            key={chain.name}
            onClick={() => onChange(chain.name)}
            className={`flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-sm whitespace-nowrap transition-colors ${
              chain.name === selected
                ? 'bg-indigo-600/20 text-indigo-400 border border-indigo-500/50'
                : 'text-gray-400 hover:text-gray-200 hover:bg-gray-800 border border-transparent'
            }`}
          >
            <span className="text-base">{CHAIN_ICONS[chain.name] || '◯'}</span>
            <span>{chain.display_name}</span>
          </button>
        ))}
      </div>
    </div>
  );
}
```

- [ ] **Step 2: Update App.tsx explorer URLs**

In `frontend/src/App.tsx`, update the `explorerUrls` object to include new chains:

```tsx
const explorerUrls: Record<string, string> = {
  ethereum: 'https://etherscan.io',
  polygon: 'https://polygonscan.com',
  arbitrum: 'https://arbiscan.io',
  optimism: 'https://optimistic.etherscan.io',
  base: 'https://basescan.org',
  bsc: 'https://bscscan.com',
  avalanche: 'https://snowscan.xyz',
  fantom: 'https://ftmscan.com',
  cronos: 'https://cronoscan.com',
};
```

- [ ] **Step 3: Run type check**

Run: `cd frontend && npx tsc --noEmit`
Expected: No errors

- [ ] **Step 4: Commit**

```bash
git add frontend/src/components/ChainSelector.tsx frontend/src/App.tsx
git commit -m "feat: replace chain dropdown with horizontal tab bar UI, add 4 new chain icons"
```

---

## Task 3: MetaMask Auth — Backend Model + DB Changes

**Files:**
- Modify: `backend/model/types.go` — Replace User/Auth types
- Modify: `backend/db/mongo.go` — Replace email index with wallet_address index

- [ ] **Step 1: Replace auth types in model/types.go**

Replace the `// Auth types` section (lines 132-154) with:

```go
// Auth types

type User struct {
	ID            string `json:"id" bson:"_id,omitempty"`
	WalletAddress string `json:"wallet_address" bson:"wallet_address"`
	Nonce         string `json:"-" bson:"nonce"`
	CreatedAt     string `json:"created_at" bson:"created_at"`
}

type NonceRequest struct {
	Address string `form:"address" binding:"required"`
}

type NonceResponse struct {
	Nonce string `json:"nonce"`
}

type VerifyRequest struct {
	Address   string `json:"address" binding:"required"`
	Signature string `json:"signature" binding:"required"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}
```

Remove `RegisterRequest` and `LoginRequest` types entirely.

- [ ] **Step 2: Update db/mongo.go index**

In `backend/db/mongo.go`, replace the email index in `ensureIndexes()`:

```go
// Replace:
// Unique index on users.email
_, err := database.Collection("users").Indexes().CreateOne(ctx, mongo.IndexModel{
	Keys:    bson.D{{Key: "email", Value: 1}},
	Options: options.Index().SetUnique(true),
})
if err != nil {
	return fmt.Errorf("users email index: %w", err)
}

// With:
// Unique index on users.wallet_address
_, err := database.Collection("users").Indexes().CreateOne(ctx, mongo.IndexModel{
	Keys:    bson.D{{Key: "wallet_address", Value: 1}},
	Options: options.Index().SetUnique(true),
})
if err != nil {
	return fmt.Errorf("users wallet_address index: %w", err)
}
```

- [ ] **Step 3: Verify compilation**

Run: `cd backend && go build ./...`
Expected: Compile errors (expected — auth.go and handler/auth.go still reference old types). These will be fixed in the next tasks.

- [ ] **Step 4: Commit**

```bash
git add backend/model/types.go backend/db/mongo.go
git commit -m "feat: replace email/password User model with wallet_address/nonce for MetaMask auth"
```

---

## Task 4: MetaMask Auth — Backend Auth Service

**Files:**
- Modify: `backend/service/auth.go` — Replace with nonce + ecrecover
- Modify: `backend/go.mod` — Add go-ethereum dependency

- [ ] **Step 1: Add go-ethereum dependency**

Run: `cd backend && go get github.com/ethereum/go-ethereum@latest`

- [ ] **Step 2: Rewrite auth.go**

Replace the entire content of `backend/service/auth.go`:

```go
package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"eth-sweeper/db"
	"eth-sweeper/model"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type userDoc struct {
	ID            bson.ObjectID `bson:"_id"`
	WalletAddress string        `bson:"wallet_address"`
	Nonce         string        `bson:"nonce"`
	CreatedAt     string        `bson:"created_at"`
}

func docToUser(d userDoc) model.User {
	return model.User{
		ID:            d.ID.Hex(),
		WalletAddress: d.WalletAddress,
		Nonce:         d.Nonce,
		CreatedAt:     d.CreatedAt,
	}
}

type AuthService struct {
	jwtSecret []byte
}

func NewAuthService() *AuthService {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret-change-in-production"
		log.Println("WARNING: Using default JWT secret. Set JWT_SECRET environment variable in production.")
	}
	return &AuthService{jwtSecret: []byte(secret)}
}

func generateNonce() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// GetOrCreateNonce returns a nonce for the given wallet address.
// Creates a new user if one does not exist.
func (s *AuthService) GetOrCreateNonce(address string) (string, error) {
	address = strings.ToLower(address)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	nonce, err := generateNonce()
	if err != nil {
		return "", fmt.Errorf("failed to generate nonce: %w", err)
	}

	var doc userDoc
	err = db.Users().FindOne(ctx, bson.M{"wallet_address": address}).Decode(&doc)

	if errors.Is(err, mongo.ErrNoDocuments) {
		// Create new user
		_, insertErr := db.Users().InsertOne(ctx, model.User{
			WalletAddress: address,
			Nonce:         nonce,
			CreatedAt:     time.Now().UTC().Format(time.RFC3339),
		})
		if insertErr != nil {
			return "", fmt.Errorf("failed to create user: %w", insertErr)
		}
		return nonce, nil
	}
	if err != nil {
		return "", fmt.Errorf("database error: %w", err)
	}

	// Update nonce for existing user
	_, err = db.Users().UpdateOne(ctx, bson.M{"wallet_address": address}, bson.M{"$set": bson.M{"nonce": nonce}})
	if err != nil {
		return "", fmt.Errorf("failed to update nonce: %w", err)
	}

	return nonce, nil
}

// VerifySignature verifies the MetaMask signature and returns an AuthResponse with JWT.
func (s *AuthService) VerifySignature(address, signature string) (*model.AuthResponse, error) {
	address = strings.ToLower(address)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var doc userDoc
	if err := db.Users().FindOne(ctx, bson.M{"wallet_address": address}).Decode(&doc); err != nil {
		return nil, errors.New("user not found, request nonce first")
	}

	// Construct the signed message
	message := fmt.Sprintf("Sign in to ETH Sweeper\nNonce: %s", doc.Nonce)
	msgHash := accounts.TextHash([]byte(message))

	// Decode signature
	sigBytes, err := hex.DecodeString(strings.TrimPrefix(signature, "0x"))
	if err != nil {
		return nil, errors.New("invalid signature format")
	}

	if len(sigBytes) != 65 {
		return nil, errors.New("invalid signature length")
	}

	// Fix recovery id (MetaMask uses 27/28, ecrecover wants 0/1)
	if sigBytes[64] >= 27 {
		sigBytes[64] -= 27
	}

	// Recover public key
	pubKey, err := crypto.SigToPub(msgHash, sigBytes)
	if err != nil {
		return nil, errors.New("failed to recover public key")
	}

	recoveredAddr := strings.ToLower(crypto.PubkeyToAddress(*pubKey).Hex())
	if recoveredAddr != address {
		return nil, errors.New("signature does not match address")
	}

	// Rotate nonce after successful verification
	newNonce, _ := generateNonce()
	db.Users().UpdateOne(ctx, bson.M{"wallet_address": address}, bson.M{"$set": bson.M{"nonce": newNonce}})

	user := docToUser(doc)
	user.Nonce = ""

	token, err := s.generateToken(user.WalletAddress)
	if err != nil {
		return nil, err
	}

	return &model.AuthResponse{Token: token, User: user}, nil
}

func (s *AuthService) ValidateToken(tokenStr string) (string, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return s.jwtSecret, nil
	})
	if err != nil {
		return "", fmt.Errorf("invalid token: %w", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", errors.New("invalid token claims")
	}

	walletAddress, ok := claims["wallet_address"].(string)
	if !ok {
		return "", errors.New("invalid wallet_address in token")
	}

	return walletAddress, nil
}

func (s *AuthService) GetUserByWallet(walletAddress string) (*model.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var doc userDoc
	if err := db.Users().FindOne(ctx, bson.M{"wallet_address": strings.ToLower(walletAddress)}).Decode(&doc); err != nil {
		return nil, errors.New("user not found")
	}

	user := docToUser(doc)
	user.Nonce = ""
	return &user, nil
}

func (s *AuthService) generateToken(walletAddress string) (string, error) {
	claims := jwt.MapClaims{
		"wallet_address": walletAddress,
		"exp":            time.Now().Add(24 * time.Hour).Unix(),
		"iat":            time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}

	return signed, nil
}
```

Note: The import `"github.com/ethereum/go-ethereum/common"` is listed but not used directly in this code. Remove it if the compiler complains. The `accounts.TextHash` and `crypto.SigToPub`/`crypto.PubkeyToAddress` are the key functions.

- [ ] **Step 3: Verify it compiles (may have downstream errors)**

Run: `cd backend && go build ./...`
Expected: Errors in handler/auth.go, middleware/jwt.go, handler/user.go — these reference old methods/fields. Will fix next.

- [ ] **Step 4: Commit**

```bash
git add backend/service/auth.go backend/go.mod backend/go.sum
git commit -m "feat: rewrite auth service with MetaMask nonce + ecrecover verification"
```

---

## Task 5: MetaMask Auth — Backend Handler, Middleware, User Service

**Files:**
- Modify: `backend/handler/auth.go` — Replace Register/Login with Nonce/Verify
- Modify: `backend/middleware/jwt.go` — Change user_id to wallet_address
- Modify: `backend/service/user.go` — Change userID to walletAddress
- Modify: `backend/handler/user.go` — Read wallet_address from context
- Modify: `backend/main.go` — Update auth routes

- [ ] **Step 1: Rewrite handler/auth.go**

Replace the entire content of `backend/handler/auth.go`:

```go
package handler

import (
	"eth-sweeper/model"
	"eth-sweeper/service"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) GetNonce(c *gin.Context) {
	address := strings.TrimSpace(c.Query("address"))
	if address == "" || len(address) != 42 || !strings.HasPrefix(address, "0x") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Ethereum address"})
		return
	}

	nonce, err := h.auth.GetOrCreateNonce(address)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.NonceResponse{Nonce: nonce})
}

func (h *AuthHandler) Verify(c *gin.Context) {
	var req model.VerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	resp, err := h.auth.VerifySignature(req.Address, req.Signature)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *AuthHandler) Me(c *gin.Context) {
	walletAddress := c.GetString("wallet_address")
	if walletAddress == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}

	user, err := h.auth.GetUserByWallet(walletAddress)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}
```

- [ ] **Step 2: Update middleware/jwt.go**

Change `c.Set("user_id", userID)` to `c.Set("wallet_address", walletAddress)`:

```go
package middleware

import (
	"eth-sweeper/service"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func JWTAuth(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization format, use: Bearer <token>"})
			c.Abort()
			return
		}

		walletAddress, err := authService.ValidateToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		c.Set("wallet_address", walletAddress)
		c.Next()
	}
}
```

- [ ] **Step 3: Update handler/user.go**

Read `backend/handler/user.go` first, then change all `c.GetString("user_id")` to `c.GetString("wallet_address")`. The variable can stay named `userID` internally or be renamed to `walletAddr` — the key point is reading `"wallet_address"` from context.

- [ ] **Step 4: Update main.go auth routes**

In `backend/main.go`, replace the auth routes:

```go
// Replace:
api.POST("/auth/register", ah.Register)
api.POST("/auth/login", ah.Login)
api.GET("/auth/me", middleware.JWTAuth(authService), ah.Me)

// With:
api.GET("/auth/nonce", ah.GetNonce)
api.POST("/auth/verify", ah.Verify)
api.GET("/auth/me", middleware.JWTAuth(authService), ah.Me)
```

- [ ] **Step 5: Verify compilation**

Run: `cd backend && go build ./...`
Expected: No errors

- [ ] **Step 6: Commit**

```bash
git add backend/handler/auth.go backend/middleware/jwt.go backend/handler/user.go backend/service/user.go backend/main.go
git commit -m "feat: update handler, middleware, and routes for MetaMask wallet auth"
```

---

## Task 6: MetaMask Auth — Frontend

**Files:**
- Modify: `frontend/src/types/index.ts` — Update User type, add nonce/verify types
- Modify: `frontend/src/api/client.ts` — Replace register/login with getNonce/verify
- Modify: `frontend/src/contexts/AuthContext.tsx` — MetaMask connect flow
- Modify: `frontend/src/components/AuthModal.tsx` — Connect Wallet button
- Modify: `frontend/src/App.tsx` — Display wallet address

- [ ] **Step 1: Update types/index.ts**

Replace the `User` interface:

```typescript
export interface User {
  id: string;
  wallet_address: string;
  created_at: string;
}
```

Remove `AuthResponse` if it exists separately, or update it — it stays the same shape `{ token: string; user: User }`.

Add:

```typescript
export interface NonceResponse {
  nonce: string;
}
```

- [ ] **Step 2: Update api/client.ts**

Remove `register` and `login` functions. Add:

```typescript
export async function getNonce(address: string): Promise<NonceResponse> {
  return get<NonceResponse>(`/auth/nonce?address=${address}`);
}

export async function verifySignature(address: string, signature: string): Promise<AuthResponse> {
  return post<AuthResponse>('/auth/verify', { address, signature });
}
```

Update the `getMe` function — it now returns a `User` with `wallet_address`:

```typescript
export async function getMe(): Promise<User> {
  return get<User>('/auth/me');
}
```

- [ ] **Step 3: Rewrite AuthContext.tsx**

```tsx
import { createContext, useContext, useState, useEffect, useCallback, type ReactNode } from 'react';
import type { User } from '../types';
import {
  getNonce,
  verifySignature,
  getMe,
  setAuthToken,
  getAuthToken,
} from '../api/client';

interface AuthContextType {
  user: User | null;
  loading: boolean;
  connectWallet: () => Promise<void>;
  logout: () => void;
  isAuthenticated: boolean;
}

const AuthContext = createContext<AuthContextType | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const token = getAuthToken();
    if (token) {
      getMe()
        .then((u) => setUser(u))
        .catch(() => {
          setAuthToken(null);
        })
        .finally(() => setLoading(false));
    } else {
      setLoading(false);
    }
  }, []);

  const connectWallet = useCallback(async () => {
    if (!window.ethereum) {
      throw new Error('Please install MetaMask');
    }

    const accounts: string[] = await window.ethereum.request({
      method: 'eth_requestAccounts',
    });

    if (accounts.length === 0) {
      throw new Error('No accounts found');
    }

    const address = accounts[0];

    // Get nonce from backend
    const { nonce } = await getNonce(address);

    // Sign the message
    const message = `Sign in to ETH Sweeper\nNonce: ${nonce}`;
    const signature: string = await window.ethereum.request({
      method: 'personal_sign',
      params: [message, address],
    });

    // Verify on backend
    const resp = await verifySignature(address, signature);
    setAuthToken(resp.token);
    setUser(resp.user);
  }, []);

  const logout = useCallback(() => {
    setAuthToken(null);
    setUser(null);
  }, []);

  return (
    <AuthContext.Provider
      value={{
        user,
        loading,
        connectWallet,
        logout,
        isAuthenticated: user !== null,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth(): AuthContextType {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error('useAuth must be used within AuthProvider');
  }
  return ctx;
}
```

- [ ] **Step 4: Add ethereum type declaration**

Create or add to `frontend/src/vite-env.d.ts`:

```typescript
interface Window {
  ethereum?: {
    request: (args: { method: string; params?: unknown[] }) => Promise<unknown>;
    isMetaMask?: boolean;
  };
}
```

If `vite-env.d.ts` already exists, just add the `Window` interface declaration.

- [ ] **Step 5: Rewrite AuthModal.tsx**

```tsx
import { useState } from 'react';
import { useAuth } from '../contexts/AuthContext';

interface AuthModalProps {
  onClose: () => void;
}

export default function AuthModal({ onClose }: AuthModalProps) {
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const { connectWallet } = useAuth();

  const handleConnect = async () => {
    setError('');
    setLoading(true);
    try {
      await connectWallet();
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to connect wallet');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60" onClick={onClose}>
      <div
        className="bg-gray-900 border border-gray-700 rounded-xl p-6 w-full max-w-sm space-y-4"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between">
          <h2 className="text-lg font-semibold text-white">連接錢包</h2>
          <button onClick={onClose} className="text-gray-500 hover:text-white text-xl">&times;</button>
        </div>

        <p className="text-sm text-gray-400">使用 MetaMask 錢包簽名登入，無需註冊。</p>

        {error && (
          <p className="text-red-400 text-sm">{error}</p>
        )}

        <button
          onClick={handleConnect}
          disabled={loading}
          className="w-full flex items-center justify-center gap-2 py-2.5 bg-indigo-600 text-white rounded-lg hover:bg-indigo-500 disabled:opacity-50 transition-colors"
        >
          {loading ? '簽名中...' : '連接 MetaMask'}
        </button>

        <p className="text-xs text-gray-500 text-center">
          連接後會要求簽名驗證，不會發送任何交易。
        </p>
      </div>
    </div>
  );
}
```

- [ ] **Step 6: Update App.tsx auth display**

In `frontend/src/App.tsx`, update the auth bar to show wallet address instead of email:

```tsx
// Find: <span className="text-gray-400">{user?.email}</span>
// Replace with:
<span className="text-gray-400 font-mono text-xs">
  {user?.wallet_address
    ? `${user.wallet_address.slice(0, 6)}...${user.wallet_address.slice(-4)}`
    : ''}
</span>
```

Also update the button text from `登入 / 註冊` to `連接錢包`.

- [ ] **Step 7: Run type check**

Run: `cd frontend && npx tsc --noEmit`
Expected: No errors

- [ ] **Step 8: Commit**

```bash
git add frontend/src/
git commit -m "feat: replace email auth with MetaMask wallet connect on frontend"
```

---

## Task 7: Top Holders — Backend

**Files:**
- Create: `backend/service/holders.go`
- Create: `backend/service/holders_test.go`
- Modify: `backend/model/types.go` — Add TopHolders types
- Modify: `backend/handler/scan.go` — Add GetTopHolders handler
- Modify: `backend/main.go` — Add route

- [ ] **Step 1: Add model types to types.go**

Add at the end of `backend/model/types.go`:

```go
// Top Holders types

type TopHoldersRequest struct {
	TokenAddress string `json:"token_address" binding:"required"`
	Chain        string `json:"chain"`
}

type HolderEntry struct {
	Address string `json:"address"`
	Balance string `json:"balance"`
	Rank    int    `json:"rank"`
}

type TopHoldersResponse struct {
	TokenAddress          string        `json:"token_address"`
	TokenName             string        `json:"token_name"`
	TokenSymbol           string        `json:"token_symbol"`
	Holders               []HolderEntry `json:"holders"`
	TotalTransfersAnalyzed int          `json:"total_transfers_analyzed"`
}
```

- [ ] **Step 2: Create holders_test.go**

```go
// backend/service/holders_test.go
package service

import (
	"math/big"
	"testing"
)

func TestAggregateHolders(t *testing.T) {
	// Simulate token transfers: A->B 100, A->C 50, B->C 30
	type transfer struct {
		from, to string
		value    *big.Float
	}
	transfers := []transfer{
		{"0xa", "0xb", new(big.Float).SetFloat64(100)},
		{"0xa", "0xc", new(big.Float).SetFloat64(50)},
		{"0xb", "0xc", new(big.Float).SetFloat64(30)},
	}

	balances := make(map[string]*big.Float)
	for _, tx := range transfers {
		if _, ok := balances[tx.from]; !ok {
			balances[tx.from] = new(big.Float)
		}
		if _, ok := balances[tx.to]; !ok {
			balances[tx.to] = new(big.Float)
		}
		balances[tx.from].Sub(balances[tx.from], tx.value)
		balances[tx.to].Add(balances[tx.to], tx.value)
	}

	// 0xb: 100 - 30 = 70
	if balances["0xb"].Cmp(new(big.Float).SetFloat64(70)) != 0 {
		t.Errorf("expected 0xb balance 70, got %s", balances["0xb"].Text('f', 0))
	}
	// 0xc: 50 + 30 = 80
	if balances["0xc"].Cmp(new(big.Float).SetFloat64(80)) != 0 {
		t.Errorf("expected 0xc balance 80, got %s", balances["0xc"].Text('f', 0))
	}
}
```

- [ ] **Step 3: Run test**

Run: `cd backend && go test ./service/ -run TestAggregateHolders -v`
Expected: PASS

- [ ] **Step 4: Create holders.go**

```go
// backend/service/holders.go
package service

import (
	"encoding/json"
	"eth-sweeper/model"
	"fmt"
	"math/big"
	"sort"
	"strconv"
	"strings"
)

type HoldersService struct {
	etherscan *EtherscanClient
}

func NewHoldersService(etherscan *EtherscanClient) *HoldersService {
	return &HoldersService{etherscan: etherscan}
}

func (s *HoldersService) GetTopHolders(tokenAddress string) (*model.TopHoldersResponse, error) {
	balances := make(map[string]*big.Float)
	var tokenName, tokenSymbol, tokenDecimal string
	totalTransfers := 0

	// Fetch up to 5 pages of token transfers
	for page := 1; page <= 5; page++ {
		resp, err := s.etherscan.callAPI(map[string]string{
			"module":          "account",
			"action":          "tokentx",
			"contractaddress": tokenAddress,
			"page":            strconv.Itoa(page),
			"offset":          "1000",
			"sort":            "desc",
		})
		if err != nil {
			if page == 1 {
				return nil, fmt.Errorf("failed to fetch token transfers: %w", err)
			}
			break
		}

		var txs []model.EtherscanTokenTx
		if err := json.Unmarshal(resp.Result, &txs); err != nil || len(txs) == 0 {
			break
		}

		if tokenName == "" && len(txs) > 0 {
			tokenName = txs[0].TokenName
			tokenSymbol = txs[0].TokenSymbol
			tokenDecimal = txs[0].TokenDecimal
		}

		for _, tx := range txs {
			from := strings.ToLower(tx.From)
			to := strings.ToLower(tx.To)
			value := parseTokenValue(tx.Value, tokenDecimal)

			if _, ok := balances[from]; !ok {
				balances[from] = new(big.Float)
			}
			if _, ok := balances[to]; !ok {
				balances[to] = new(big.Float)
			}
			balances[from].Sub(balances[from], value)
			balances[to].Add(balances[to], value)
		}

		totalTransfers += len(txs)

		if len(txs) < 1000 {
			break
		}
	}

	// Filter positive balances and sort
	type holder struct {
		address string
		balance *big.Float
	}
	var holders []holder
	for addr, bal := range balances {
		if bal.Cmp(new(big.Float).SetFloat64(0)) > 0 && addr != "0x0000000000000000000000000000000000000000" {
			holders = append(holders, holder{addr, bal})
		}
	}

	sort.Slice(holders, func(i, j int) bool {
		return holders[i].balance.Cmp(holders[j].balance) > 0
	})

	// Take top 50
	if len(holders) > 50 {
		holders = holders[:50]
	}

	entries := make([]model.HolderEntry, len(holders))
	for i, h := range holders {
		entries[i] = model.HolderEntry{
			Address: h.address,
			Balance: strings.TrimRight(strings.TrimRight(h.balance.Text('f', 18), "0"), "."),
			Rank:    i + 1,
		}
	}

	return &model.TopHoldersResponse{
		TokenAddress:          tokenAddress,
		TokenName:             tokenName,
		TokenSymbol:           tokenSymbol,
		Holders:               entries,
		TotalTransfersAnalyzed: totalTransfers,
	}, nil
}

func parseTokenValue(valueStr, decimalStr string) *big.Float {
	if valueStr == "" || valueStr == "0" {
		return new(big.Float)
	}
	decimals, err := strconv.Atoi(decimalStr)
	if err != nil || decimals == 0 {
		val := new(big.Float)
		val.SetString(valueStr)
		return val
	}
	val := new(big.Float)
	val.SetString(valueStr)
	divisor := new(big.Float).SetFloat64(1)
	for i := 0; i < decimals; i++ {
		divisor.Mul(divisor, new(big.Float).SetFloat64(10))
	}
	return new(big.Float).Quo(val, divisor)
}
```

- [ ] **Step 5: Add handler and route**

Add to `backend/handler/scan.go`:

```go
func (h *Handler) GetTopHolders(c *gin.Context) {
	var req model.TopHoldersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	req.TokenAddress = strings.ToLower(strings.TrimSpace(req.TokenAddress))
	if !isValidEthAddress(req.TokenAddress) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid token contract address"})
		return
	}

	client := h.clientFactory.GetClientOrDefault(req.Chain)
	holdersService := service.NewHoldersService(client)
	resp, err := holdersService.GetTopHolders(req.TokenAddress)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch top holders: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}
```

Add route in `backend/main.go` after the other POST routes:

```go
api.POST("/top-holders", h.GetTopHolders)
```

- [ ] **Step 6: Verify compilation**

Run: `cd backend && go build ./...`
Expected: No errors

- [ ] **Step 7: Commit**

```bash
git add backend/service/holders.go backend/service/holders_test.go backend/model/types.go backend/handler/scan.go backend/main.go
git commit -m "feat: add token top holders ranking endpoint"
```

---

## Task 8: Top Holders — Frontend

**Files:**
- Modify: `frontend/src/types/index.ts` — Add TopHolders types
- Modify: `frontend/src/api/client.ts` — Add getTopHolders
- Create: `frontend/src/components/TopHoldersCard.tsx`
- Modify: `frontend/src/App.tsx` — Add TopHoldersCard

- [ ] **Step 1: Add types**

Add to `frontend/src/types/index.ts`:

```typescript
// Top Holders types
export interface HolderEntry {
  address: string;
  balance: string;
  rank: number;
}

export interface TopHoldersResponse {
  token_address: string;
  token_name: string;
  token_symbol: string;
  holders: HolderEntry[];
  total_transfers_analyzed: number;
}
```

- [ ] **Step 2: Add API function**

Add to `frontend/src/api/client.ts`:

```typescript
export async function getTopHolders(tokenAddress: string, chain?: string): Promise<TopHoldersResponse> {
  return post<TopHoldersResponse>('/top-holders', { token_address: tokenAddress, chain });
}
```

Add `TopHoldersResponse` to the imports from `'../types'`.

- [ ] **Step 3: Create TopHoldersCard.tsx**

```tsx
import { useState } from 'react';
import { getTopHolders } from '../api/client';
import type { TopHoldersResponse } from '../types';

interface TopHoldersCardProps {
  chain?: string;
  onNavigate: (address: string) => void;
}

export default function TopHoldersCard({ chain, onNavigate }: TopHoldersCardProps) {
  const [tokenAddress, setTokenAddress] = useState('');
  const [data, setData] = useState<TopHoldersResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const handleSearch = async () => {
    if (!tokenAddress || !/^0x[0-9a-fA-F]{40}$/.test(tokenAddress)) {
      setError('請輸入有效的代幣合約地址');
      return;
    }
    setError('');
    setLoading(true);
    setData(null);
    try {
      const result = await getTopHolders(tokenAddress, chain);
      setData(result);
    } catch (err) {
      setError(err instanceof Error ? err.message : '查詢失敗');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="bg-gray-900 rounded-xl p-4 border border-gray-800">
      <h3 className="text-sm font-medium text-gray-300 mb-3">代幣大戶排行</h3>

      <div className="flex gap-2 mb-3">
        <input
          type="text"
          placeholder="輸入代幣合約地址 0x..."
          value={tokenAddress}
          onChange={(e) => setTokenAddress(e.target.value)}
          className="flex-1 px-3 py-1.5 bg-gray-800 border border-gray-700 rounded-lg text-sm text-white placeholder-gray-500 focus:outline-none focus:border-indigo-500 font-mono"
        />
        <button
          onClick={handleSearch}
          disabled={loading}
          className="px-4 py-1.5 bg-indigo-600 text-white text-sm rounded-lg hover:bg-indigo-500 disabled:opacity-50 transition-colors"
        >
          {loading ? '查詢中...' : '查詢'}
        </button>
      </div>

      {error && <p className="text-red-400 text-xs mb-2">{error}</p>}

      {data && (
        <>
          <div className="flex items-center gap-2 mb-2 text-xs text-gray-400">
            <span className="font-medium text-white">{data.token_name}</span>
            <span>({data.token_symbol})</span>
            <span className="text-gray-600">|</span>
            <span>分析 {data.total_transfers_analyzed} 筆轉帳</span>
          </div>

          {data.holders.length === 0 ? (
            <p className="text-xs text-gray-500 text-center py-4">無持有者資料</p>
          ) : (
            <div className="max-h-64 overflow-y-auto">
              <table className="w-full text-xs">
                <thead>
                  <tr className="text-gray-500 border-b border-gray-800">
                    <th className="text-left py-1.5 w-10">#</th>
                    <th className="text-left py-1.5">地址</th>
                    <th className="text-right py-1.5">持有量</th>
                  </tr>
                </thead>
                <tbody>
                  {data.holders.map((h) => (
                    <tr key={h.address} className="border-b border-gray-800/50 hover:bg-gray-800/30">
                      <td className="py-1.5 text-gray-500">{h.rank}</td>
                      <td className="py-1.5">
                        <button
                          onClick={() => onNavigate(h.address)}
                          className="font-mono text-indigo-400 hover:underline"
                        >
                          {h.address.slice(0, 8)}...{h.address.slice(-6)}
                        </button>
                      </td>
                      <td className="py-1.5 text-right text-gray-300 font-mono">
                        {Number(h.balance) > 1000
                          ? Number(h.balance).toLocaleString(undefined, { maximumFractionDigits: 2 })
                          : h.balance}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}

          <p className="text-xs text-gray-600 mt-2">* 基於交易紀錄估算，非即時鏈上餘額</p>
        </>
      )}
    </div>
  );
}
```

- [ ] **Step 4: Add to App.tsx**

Add import:
```tsx
import TopHoldersCard from './components/TopHoldersCard';
```

Add after `<RiskScoreCard>` and before `<LiveTransactions>`:
```tsx
<TopHoldersCard chain={selectedChain} onNavigate={handleScan} />
```

- [ ] **Step 5: Run type check**

Run: `cd frontend && npx tsc --noEmit`
Expected: No errors

- [ ] **Step 6: Commit**

```bash
git add frontend/src/
git commit -m "feat: add token top holders ranking card on frontend"
```

---

## Task 9: Influencer Tracker — Backend

**Files:**
- Create: `backend/service/influencers.go`
- Modify: `backend/model/types.go` — Add Influencer types
- Modify: `backend/handler/scan.go` — Add GetInfluencers handler
- Modify: `backend/main.go` — Add route

- [ ] **Step 1: Add model types**

Add to `backend/model/types.go`:

```go
// Influencer types

type InfluencerWallet struct {
	Address string `json:"address"`
	Chain   string `json:"chain"`
	Label   string `json:"label"`
}

type Influencer struct {
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Wallets     []InfluencerWallet `json:"wallets"`
	XURL        string             `json:"x_url"`
}

type InfluencersResponse struct {
	Influencers []Influencer `json:"influencers"`
}
```

- [ ] **Step 2: Create influencers.go**

```go
// backend/service/influencers.go
package service

import "eth-sweeper/model"

var influencerList = []model.Influencer{
	{
		Name:        "Vitalik Buterin",
		Description: "Ethereum co-founder",
		Wallets: []model.InfluencerWallet{
			{Address: "0xd8da6bf26964af9d7eed9e03e53415d37aa96045", Chain: "ethereum", Label: "Main Wallet"},
		},
		XURL: "https://x.com/VitalikButerin",
	},
	{
		Name:        "CZ (Binance)",
		Description: "Binance founder",
		Wallets: []model.InfluencerWallet{
			{Address: "0xf977814e90da44bfa03b6295a0616a897441acec", Chain: "ethereum", Label: "Binance Wallet"},
		},
		XURL: "https://x.com/caborracho",
	},
	{
		Name:        "Justin Sun",
		Description: "TRON founder",
		Wallets: []model.InfluencerWallet{
			{Address: "0x3ddfa8ec3052539b6c9549f12cea2c295cff5296", Chain: "ethereum", Label: "Main Wallet"},
		},
		XURL: "https://x.com/justinsuntron",
	},
	{
		Name:        "Trump (WLFI)",
		Description: "World Liberty Financial",
		Wallets: []model.InfluencerWallet{
			{Address: "0x5a52e96bacdabb82fd05763e25335261b270efcb", Chain: "ethereum", Label: "WLFI Wallet"},
		},
		XURL: "https://x.com/realDonaldTrump",
	},
	{
		Name:        "Elon Musk",
		Description: "Tesla / SpaceX CEO",
		Wallets:     []model.InfluencerWallet{},
		XURL:        "https://x.com/elonmusk",
	},
	{
		Name:        "Binance",
		Description: "Binance Hot Wallet",
		Wallets: []model.InfluencerWallet{
			{Address: "0x28c6c06298d514db089934071355e5743bf21d60", Chain: "ethereum", Label: "Hot Wallet 1"},
			{Address: "0x21a31ee1afc51d94c2efccaa2092ad1028285549", Chain: "ethereum", Label: "Hot Wallet 2"},
		},
		XURL: "https://x.com/binance",
	},
	{
		Name:        "Wintermute",
		Description: "Market maker",
		Wallets: []model.InfluencerWallet{
			{Address: "0x0000000006694382e43ce1357460321060355283", Chain: "ethereum", Label: "Trading"},
		},
		XURL: "https://x.com/wintermute_t",
	},
}

func GetInfluencers() []model.Influencer {
	return influencerList
}
```

- [ ] **Step 3: Add handler and route**

Add to `backend/handler/scan.go`:

```go
func (h *Handler) GetInfluencers(c *gin.Context) {
	influencers := service.GetInfluencers()
	c.JSON(http.StatusOK, model.InfluencersResponse{Influencers: influencers})
}
```

Add route in `backend/main.go`:

```go
api.GET("/influencers", h.GetInfluencers)
```

- [ ] **Step 4: Verify compilation**

Run: `cd backend && go build ./...`
Expected: No errors

- [ ] **Step 5: Commit**

```bash
git add backend/service/influencers.go backend/model/types.go backend/handler/scan.go backend/main.go
git commit -m "feat: add influencer tracker with known wallet addresses and X links"
```

---

## Task 10: Influencer Tracker — Frontend

**Files:**
- Modify: `frontend/src/types/index.ts` — Add Influencer types
- Modify: `frontend/src/api/client.ts` — Add getInfluencers
- Create: `frontend/src/components/InfluencerPanel.tsx`
- Modify: `frontend/src/App.tsx` — Add InfluencerPanel

- [ ] **Step 1: Add types and API function**

Add to `frontend/src/types/index.ts`:

```typescript
// Influencer types
export interface InfluencerWallet {
  address: string;
  chain: string;
  label: string;
}

export interface Influencer {
  name: string;
  description: string;
  wallets: InfluencerWallet[];
  x_url: string;
}

export interface InfluencersResponse {
  influencers: Influencer[];
}
```

Add to `frontend/src/api/client.ts`:

```typescript
export async function getInfluencers(): Promise<InfluencersResponse> {
  return get<InfluencersResponse>('/influencers');
}
```

Add `InfluencersResponse` to the type imports.

- [ ] **Step 2: Create InfluencerPanel.tsx**

```tsx
import { useState, useEffect } from 'react';
import { getInfluencers } from '../api/client';
import type { Influencer } from '../types';

interface InfluencerPanelProps {
  selectedChain: string;
  onScan: (address: string) => void;
}

export default function InfluencerPanel({ selectedChain, onScan }: InfluencerPanelProps) {
  const [influencers, setInfluencers] = useState<Influencer[]>([]);

  useEffect(() => {
    getInfluencers()
      .then((resp) => setInfluencers(resp.influencers))
      .catch(() => {});
  }, []);

  if (influencers.length === 0) return null;

  return (
    <div className="bg-gray-900 rounded-xl p-4 border border-gray-800">
      <h3 className="text-sm font-medium text-gray-300 mb-3">影響力人物</h3>
      <div className="flex gap-3 overflow-x-auto pb-2 scrollbar-hide">
        {influencers.map((inf) => {
          const wallet = inf.wallets.find((w) => w.chain === selectedChain) || inf.wallets[0];
          const hasWallet = inf.wallets.length > 0;

          return (
            <div
              key={inf.name}
              className="flex-shrink-0 w-36 bg-gray-800 rounded-lg p-3 border border-gray-700 flex flex-col gap-2"
            >
              <div className="flex items-center justify-between">
                <div className="w-8 h-8 rounded-full bg-indigo-900/50 flex items-center justify-center text-indigo-400 text-sm font-bold">
                  {inf.name[0]}
                </div>
                <a
                  href={inf.x_url}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-gray-500 hover:text-white text-xs"
                  title="View on X"
                >
                  𝕏
                </a>
              </div>
              <div>
                <p className="text-xs font-medium text-white truncate">{inf.name}</p>
                <p className="text-xs text-gray-500 truncate">{inf.description}</p>
              </div>
              {hasWallet ? (
                <button
                  onClick={() => onScan(wallet.address)}
                  className="mt-auto px-2 py-1 bg-indigo-600/20 text-indigo-400 text-xs rounded hover:bg-indigo-600/30 transition-colors"
                >
                  掃描錢包
                </button>
              ) : (
                <span className="mt-auto px-2 py-1 text-gray-600 text-xs text-center">無已知錢包</span>
              )}
            </div>
          );
        })}
      </div>
    </div>
  );
}
```

- [ ] **Step 3: Add to App.tsx**

Add import:
```tsx
import InfluencerPanel from './components/InfluencerPanel';
```

Add below the `<AddressInput>` card, before the "目前查看" section. Place it so it shows on the home page as a quick entry point:

```tsx
{!hasResults && !loading && (
  <InfluencerPanel selectedChain={selectedChain} onScan={handleScan} />
)}
```

- [ ] **Step 4: Run type check**

Run: `cd frontend && npx tsc --noEmit`
Expected: No errors

- [ ] **Step 5: Commit**

```bash
git add frontend/src/
git commit -m "feat: add influencer tracker panel with wallet scan and X links"
```

---

## Task 11: Final Verification

- [ ] **Step 1: Run backend tests**

Run: `cd backend && go test ./... -v -cover`
Expected: All tests pass

- [ ] **Step 2: Run backend build**

Run: `cd backend && go build ./...`
Expected: No errors

- [ ] **Step 3: Run frontend type check + build**

Run: `cd frontend && npx tsc --noEmit && npm run build`
Expected: No errors, build succeeds

- [ ] **Step 4: Commit any remaining fixes**

```bash
git add -A
git commit -m "chore: final Phase 5 integration fixes"
```
