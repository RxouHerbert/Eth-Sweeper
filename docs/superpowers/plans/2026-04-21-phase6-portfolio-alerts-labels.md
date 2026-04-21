# Phase 6: Portfolio Dashboard, Transaction Alerts, Address Labels Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add multi-address portfolio dashboard with USD prices, transaction alerts with browser push notifications, and crowdsourced address labels with admin review.

**Architecture:** Portfolio uses CoinGecko free API for USD prices, parallel balance fetching across 9 chains via ClientFactory. Alerts build on existing WebSocket with service worker for background push. Labels use MongoDB with admin middleware gated by ADMIN_WALLETS env var.

**Tech Stack:** CoinGecko API (no key), Service Worker API, existing Go/Gin + MongoDB + React/TypeScript stack

---

## File Structure

### Feature 1: Transaction Alerts
- Modify: `backend/service/websocket.go` — Add `Count` field to WSTxUpdate
- Create: `frontend/src/hooks/useNotifications.ts` — Notification manager
- Create: `frontend/src/components/NotificationToast.tsx` — Toast UI
- Create: `frontend/public/sw.js` — Service worker
- Modify: `frontend/src/components/LiveTransactions.tsx` — Add push toggle
- Modify: `frontend/src/hooks/useWebSocket.ts` — Pass count to callbacks

### Feature 2: Address Labels Crowdsourcing
- Modify: `backend/model/types.go` — Add CrowdLabel types
- Modify: `backend/db/mongo.go` — Add labels collection + indexes
- Create: `backend/service/crowd_labels.go` — CRUD for crowd labels
- Create: `backend/middleware/admin.go` — Admin wallet check
- Modify: `backend/handler/scan.go` — Add label handlers
- Modify: `backend/main.go` — Add label routes
- Modify: `backend/service/labels.go` — Fallback to crowd labels
- Modify: `frontend/src/types/index.ts` — Add label types
- Modify: `frontend/src/api/client.ts` — Add label API
- Modify: `frontend/src/components/NodeContextMenu.tsx` — Add submit label option

### Feature 3: Portfolio Dashboard
- Create: `backend/service/price.go` — CoinGecko price fetching with cache
- Create: `backend/service/price_test.go` — Price cache test
- Create: `backend/service/portfolio.go` — Multi-address portfolio aggregation
- Modify: `backend/model/types.go` — Add portfolio types
- Modify: `backend/handler/scan.go` — Add portfolio handler
- Modify: `backend/handler/user.go` — Add portfolio address CRUD handlers
- Modify: `backend/service/user.go` — Add portfolio address storage
- Modify: `backend/db/mongo.go` — Add portfolio_addresses collection + index
- Modify: `backend/main.go` — Add portfolio routes
- Create: `frontend/src/components/PortfolioDashboard.tsx` — Dashboard UI
- Modify: `frontend/src/types/index.ts` — Add portfolio types
- Modify: `frontend/src/api/client.ts` — Add portfolio API
- Modify: `frontend/src/App.tsx` — Add PortfolioDashboard

---

## Task 1: Transaction Alerts — Backend WebSocket Count

**Files:**
- Modify: `backend/service/websocket.go`

- [ ] **Step 1: Add Count field to WSTxUpdate**

In `backend/service/websocket.go`, change the `WSTxUpdate` struct:

```go
type WSTxUpdate struct {
	Address      string              `json:"address"`
	Chain        string              `json:"chain"`
	Transactions []model.Transaction `json:"transactions"`
	Count        int                 `json:"count"`
}
```

Then find the place in `StartPolling` where `WSTxUpdate` is constructed and add `Count: len(newTxs)`. Search for where `WSTxUpdate{` is used and add the Count field.

- [ ] **Step 2: Verify compilation**

Run: `cd backend && go build ./...`
Expected: No errors

- [ ] **Step 3: Commit**

```bash
git add backend/service/websocket.go
git commit -m "feat: add count field to WebSocket tx_update payload"
```

---

## Task 2: Transaction Alerts — In-App Toast Notifications

**Files:**
- Create: `frontend/src/hooks/useNotifications.ts`
- Create: `frontend/src/components/NotificationToast.tsx`

- [ ] **Step 1: Create useNotifications hook**

Create `frontend/src/hooks/useNotifications.ts`:

```typescript
import { useState, useCallback, useRef, useEffect } from 'react';

export interface Notification {
  id: string;
  address: string;
  chain: string;
  count: number;
  timestamp: number;
}

export function useNotifications() {
  const [notifications, setNotifications] = useState<Notification[]>([]);
  const timerRef = useRef<ReturnType<typeof setInterval>>(undefined);

  const addNotification = useCallback((address: string, chain: string, count: number) => {
    const notification: Notification = {
      id: `${Date.now()}-${Math.random().toString(36).slice(2)}`,
      address,
      chain,
      count,
      timestamp: Date.now(),
    };
    setNotifications((prev) => [notification, ...prev].slice(0, 5));
  }, []);

  const dismissNotification = useCallback((id: string) => {
    setNotifications((prev) => prev.filter((n) => n.id !== id));
  }, []);

  const clearAll = useCallback(() => {
    setNotifications([]);
  }, []);

  // Auto-dismiss after 5 seconds
  useEffect(() => {
    timerRef.current = setInterval(() => {
      const now = Date.now();
      setNotifications((prev) => prev.filter((n) => now - n.timestamp < 5000));
    }, 1000);
    return () => {
      if (timerRef.current) clearInterval(timerRef.current);
    };
  }, []);

  return { notifications, addNotification, dismissNotification, clearAll };
}
```

- [ ] **Step 2: Create NotificationToast component**

Create `frontend/src/components/NotificationToast.tsx`:

```tsx
import type { Notification } from '../hooks/useNotifications';

interface NotificationToastProps {
  notifications: Notification[];
  onDismiss: (id: string) => void;
  onNavigate: (address: string) => void;
}

export default function NotificationToast({ notifications, onDismiss, onNavigate }: NotificationToastProps) {
  if (notifications.length === 0) return null;

  return (
    <div className="fixed top-4 right-4 z-50 flex flex-col gap-2 max-w-xs">
      {notifications.map((n) => (
        <div
          key={n.id}
          className="bg-gray-800 border border-gray-700 rounded-lg p-3 shadow-xl animate-slide-in cursor-pointer hover:bg-gray-750 transition-colors"
          onClick={() => {
            onNavigate(n.address);
            onDismiss(n.id);
          }}
        >
          <div className="flex items-center justify-between gap-2">
            <div className="flex items-center gap-2 min-w-0">
              <span className="w-2 h-2 rounded-full bg-green-400 animate-pulse flex-shrink-0" />
              <span className="text-xs text-gray-300 truncate">
                {n.count} 筆新交易
              </span>
            </div>
            <button
              onClick={(e) => {
                e.stopPropagation();
                onDismiss(n.id);
              }}
              className="text-gray-500 hover:text-white text-xs flex-shrink-0"
            >
              &times;
            </button>
          </div>
          <p className="text-xs font-mono text-indigo-400 mt-1 truncate">
            {n.address.slice(0, 10)}...{n.address.slice(-6)}
          </p>
        </div>
      ))}
    </div>
  );
}
```

- [ ] **Step 3: Run type check**

Run: `cd frontend && npx tsc --noEmit`
Expected: No errors

- [ ] **Step 4: Commit**

```bash
git add frontend/src/hooks/useNotifications.ts frontend/src/components/NotificationToast.tsx
git commit -m "feat: add in-app notification toast for new transactions"
```

---

## Task 3: Transaction Alerts — Service Worker + Browser Push

**Files:**
- Create: `frontend/public/sw.js`
- Modify: `frontend/src/hooks/useNotifications.ts` — Add push support
- Modify: `frontend/src/components/LiveTransactions.tsx` — Add toggle
- Modify: `frontend/src/App.tsx` — Wire notifications

- [ ] **Step 1: Create service worker**

Create `frontend/public/sw.js`:

```javascript
self.addEventListener('message', (event) => {
  if (event.data && event.data.type === 'tx_notification') {
    const { address, count } = event.data;
    const truncated = address.slice(0, 8) + '...' + address.slice(-4);
    self.registration.showNotification('ETH Sweeper', {
      body: `${count} 筆新交易 on ${truncated}`,
      icon: '/vite.svg',
      tag: `tx-${address}`,
      renotify: true,
    });
  }
});

self.addEventListener('notificationclick', (event) => {
  event.notification.close();
  event.waitUntil(
    self.clients.matchAll({ type: 'window' }).then((clients) => {
      if (clients.length > 0) {
        clients[0].focus();
      } else {
        self.clients.openWindow('/');
      }
    })
  );
});
```

- [ ] **Step 2: Add push support to useNotifications**

In `frontend/src/hooks/useNotifications.ts`, add these functions after `clearAll`:

```typescript
  const [pushEnabled, setPushEnabled] = useState(() => {
    return localStorage.getItem('eth-sweeper-push-enabled') === 'true';
  });

  const swRef = useRef<ServiceWorkerRegistration | null>(null);

  const enablePush = useCallback(async () => {
    if (!('serviceWorker' in navigator) || !('Notification' in window)) return;

    const permission = await Notification.requestPermission();
    if (permission !== 'granted') return;

    const reg = await navigator.serviceWorker.register('/sw.js');
    swRef.current = reg;
    setPushEnabled(true);
    localStorage.setItem('eth-sweeper-push-enabled', 'true');
  }, []);

  const disablePush = useCallback(() => {
    setPushEnabled(false);
    localStorage.removeItem('eth-sweeper-push-enabled');
  }, []);

  const sendPushNotification = useCallback((address: string, chain: string, count: number) => {
    if (!pushEnabled || !swRef.current) return;
    if (document.hidden && swRef.current.active) {
      swRef.current.active.postMessage({
        type: 'tx_notification',
        address,
        chain,
        count,
      });
    }
  }, [pushEnabled]);

  // Register SW on mount if push was enabled
  useEffect(() => {
    if (pushEnabled && 'serviceWorker' in navigator) {
      navigator.serviceWorker.register('/sw.js').then((reg) => {
        swRef.current = reg;
      });
    }
  }, [pushEnabled]);
```

Update the return to include: `pushEnabled, enablePush, disablePush, sendPushNotification`.

- [ ] **Step 3: Add push toggle to LiveTransactions**

In `frontend/src/components/LiveTransactions.tsx`, add props and toggle:

```tsx
interface LiveTransactionsProps {
  address: string;
  chain: string;
  pushEnabled: boolean;
  onTogglePush: () => void;
}

export default function LiveTransactions({ address, chain, pushEnabled, onTogglePush }: LiveTransactionsProps) {
```

Add toggle button after the existing start/stop button (inside the flex header):

```tsx
        {enabled && (
          <button
            onClick={onTogglePush}
            className={`px-3 py-1 text-xs rounded-lg border transition-colors ${
              pushEnabled
                ? 'bg-green-900/30 border-green-700 text-green-400'
                : 'bg-gray-800 border-gray-700 text-gray-500 hover:text-gray-300'
            }`}
            title={pushEnabled ? '關閉桌面通知' : '開啟桌面通知'}
          >
            {pushEnabled ? '🔔' : '🔕'}
          </button>
        )}
```

- [ ] **Step 4: Wire notifications in App.tsx**

In `frontend/src/App.tsx`:

Add imports:
```tsx
import NotificationToast from './components/NotificationToast';
import { useNotifications } from './hooks/useNotifications';
```

In the component body, add:
```tsx
  const {
    notifications,
    addNotification,
    dismissNotification,
    pushEnabled,
    enablePush,
    disablePush,
    sendPushNotification,
  } = useNotifications();
```

Update the WebSocket `onNewTransactions` handler in `LiveTransactions` usage to also call `addNotification` and `sendPushNotification`. Find where `<LiveTransactions` is rendered and add the new props:

```tsx
<LiveTransactions
  address={currentAddress}
  chain={selectedChain}
  pushEnabled={pushEnabled}
  onTogglePush={() => pushEnabled ? disablePush() : enablePush()}
/>
```

Add `<NotificationToast>` at the top of the return JSX (before the main container):

```tsx
<NotificationToast
  notifications={notifications}
  onDismiss={dismissNotification}
  onNavigate={handleScan}
/>
```

To wire addNotification with WebSocket updates, modify the existing `handleNewTransactions` callback or add a new effect. The simplest approach: in `useWebSocket`'s `onNewTransactions` callback in App.tsx (or wherever LiveTransactions passes it), also call `addNotification`:

```tsx
const handleNewTxNotification = useCallback((update: WSTxUpdate) => {
  addNotification(update.address, update.chain, update.count || update.transactions.length);
  sendPushNotification(update.address, update.chain, update.count || update.transactions.length);
}, [addNotification, sendPushNotification]);
```

Pass this as an additional prop to LiveTransactions or modify LiveTransactions to accept an `onNotification` callback.

- [ ] **Step 5: Run type check**

Run: `cd frontend && npx tsc --noEmit`
Expected: No errors

- [ ] **Step 6: Commit**

```bash
git add frontend/public/sw.js frontend/src/hooks/useNotifications.ts frontend/src/components/LiveTransactions.tsx frontend/src/App.tsx
git commit -m "feat: add browser push notifications for transaction alerts"
```

---

## Task 4: Address Labels — Backend Model + DB

**Files:**
- Modify: `backend/model/types.go`
- Modify: `backend/db/mongo.go`

- [ ] **Step 1: Add model types**

Add to the end of `backend/model/types.go`:

```go
// Crowd Labels types

type CrowdLabel struct {
	ID          string `json:"id" bson:"_id,omitempty"`
	Address     string `json:"address" bson:"address"`
	Name        string `json:"name" bson:"name"`
	Tag         string `json:"tag" bson:"tag"`
	SubmittedBy string `json:"submitted_by" bson:"submitted_by"`
	Status      string `json:"status" bson:"status"`
	ReviewedBy  string `json:"reviewed_by,omitempty" bson:"reviewed_by,omitempty"`
	CreatedAt   string `json:"created_at" bson:"created_at"`
	ReviewedAt  string `json:"reviewed_at,omitempty" bson:"reviewed_at,omitempty"`
}

type SubmitLabelRequest struct {
	Address string `json:"address" binding:"required"`
	Name    string `json:"name" binding:"required"`
	Tag     string `json:"tag" binding:"required"`
}

type PendingLabelsResponse struct {
	Labels []CrowdLabel `json:"labels"`
	Total  int          `json:"total"`
}

type ReviewLabelRequest struct {
	LabelID string `json:"label_id" binding:"required"`
	Status  string `json:"status" binding:"required"`
}
```

- [ ] **Step 2: Add collection + indexes to db/mongo.go**

Add to `ensureIndexes()` in `backend/db/mongo.go`, before the `log.Println("MongoDB indexes ensured")` line:

```go
	// Compound index on labels {address, status}
	_, err = database.Collection("labels").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "address", Value: 1}, {Key: "status", Value: 1}},
	})
	if err != nil {
		return fmt.Errorf("labels address-status index: %w", err)
	}

	// Index on labels {status} for admin queries
	_, err = database.Collection("labels").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "status", Value: 1}},
	})
	if err != nil {
		return fmt.Errorf("labels status index: %w", err)
	}
```

Add collection accessor:

```go
func Labels() *mongo.Collection {
	return database.Collection("labels")
}
```

- [ ] **Step 3: Commit**

```bash
git add backend/model/types.go backend/db/mongo.go
git commit -m "feat: add crowd labels model types and MongoDB indexes"
```

---

## Task 5: Address Labels — Backend Service + Admin Middleware

**Files:**
- Create: `backend/service/crowd_labels.go`
- Create: `backend/middleware/admin.go`

- [ ] **Step 1: Create crowd_labels.go**

Create `backend/service/crowd_labels.go`:

```go
package service

import (
	"context"
	"eth-sweeper/db"
	"eth-sweeper/model"
	"fmt"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type CrowdLabelsService struct{}

func NewCrowdLabelsService() *CrowdLabelsService {
	return &CrowdLabelsService{}
}

func (s *CrowdLabelsService) SubmitLabel(walletAddress, address, name, tag string) error {
	address = strings.ToLower(address)
	validTags := map[string]bool{"exchange": true, "bridge": true, "defi": true, "nft": true, "other": true}
	if !validTags[tag] {
		return fmt.Errorf("invalid tag: %s", tag)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := db.Labels().InsertOne(ctx, model.CrowdLabel{
		Address:     address,
		Name:        name,
		Tag:         tag,
		SubmittedBy: walletAddress,
		Status:      "pending",
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return fmt.Errorf("failed to submit label: %w", err)
	}

	return nil
}

func (s *CrowdLabelsService) GetApprovedLabel(address string) (*model.CrowdLabel, error) {
	address = strings.ToLower(address)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var label model.CrowdLabel
	err := db.Labels().FindOne(ctx, bson.M{"address": address, "status": "approved"}).Decode(&label)
	if err != nil {
		return nil, err
	}

	return &label, nil
}

func (s *CrowdLabelsService) GetPendingLabels(page, pageSize int) ([]model.CrowdLabel, int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"status": "pending"}

	total, err := db.Labels().CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	skip := int64((page - 1) * pageSize)
	opts := options.Find().SetSort(bson.M{"created_at": -1}).SetSkip(skip).SetLimit(int64(pageSize))
	cursor, err := db.Labels().Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var labels []model.CrowdLabel
	if err := cursor.All(ctx, &labels); err != nil {
		return nil, 0, err
	}

	return labels, int(total), nil
}

func (s *CrowdLabelsService) ReviewLabel(adminWallet, labelID, status string) error {
	if status != "approved" && status != "rejected" {
		return fmt.Errorf("invalid status: %s", status)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	oid, err := bson.ObjectIDFromHex(labelID)
	if err != nil {
		return fmt.Errorf("invalid label ID: %w", err)
	}

	result, err := db.Labels().UpdateOne(ctx, bson.M{"_id": oid, "status": "pending"}, bson.M{
		"$set": bson.M{
			"status":      status,
			"reviewed_by": adminWallet,
			"reviewed_at": time.Now().UTC().Format(time.RFC3339),
		},
	})
	if err != nil {
		return fmt.Errorf("failed to review label: %w", err)
	}
	if result.ModifiedCount == 0 {
		return fmt.Errorf("label not found or already reviewed")
	}

	return nil
}
```

- [ ] **Step 2: Create admin middleware**

Create `backend/middleware/admin.go`:

```go
package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

func AdminAuth() gin.HandlerFunc {
	adminWallets := make(map[string]bool)
	raw := os.Getenv("ADMIN_WALLETS")
	if raw != "" {
		for _, addr := range strings.Split(raw, ",") {
			adminWallets[strings.ToLower(strings.TrimSpace(addr))] = true
		}
	}

	return func(c *gin.Context) {
		walletAddress := c.GetString("wallet_address")
		if walletAddress == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
			c.Abort()
			return
		}

		if !adminWallets[strings.ToLower(walletAddress)] {
			c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
			c.Abort()
			return
		}

		c.Next()
	}
}
```

- [ ] **Step 3: Verify compilation**

Run: `cd backend && go build ./...`
Expected: No errors

- [ ] **Step 4: Commit**

```bash
git add backend/service/crowd_labels.go backend/middleware/admin.go
git commit -m "feat: add crowd labels service and admin middleware"
```

---

## Task 6: Address Labels — Backend Handler, Routes, Label Integration

**Files:**
- Modify: `backend/handler/scan.go` — Add label handlers
- Modify: `backend/main.go` — Add routes
- Modify: `backend/service/labels.go` — Add crowd label fallback

- [ ] **Step 1: Add handler methods to scan.go**

Add to `backend/handler/scan.go`, before `isValidEthAddress`:

```go
// POST /api/labels/submit — 提交地址標籤
func (h *Handler) SubmitLabel(c *gin.Context) {
	walletAddress := c.GetString("wallet_address")

	var req model.SubmitLabelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	req.Address = strings.ToLower(strings.TrimSpace(req.Address))
	if !isValidEthAddress(req.Address) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Ethereum address"})
		return
	}

	labelsService := service.NewCrowdLabelsService()
	if err := labelsService.SubmitLabel(walletAddress, req.Address, req.Name, req.Tag); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// GET /api/labels/pending — 取得待審核標籤
func (h *Handler) GetPendingLabels(c *gin.Context) {
	page := 1
	pageSize := 20

	labelsService := service.NewCrowdLabelsService()
	labels, total, err := labelsService.GetPendingLabels(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch pending labels: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.PendingLabelsResponse{Labels: labels, Total: total})
}

// POST /api/labels/review — 審核標籤
func (h *Handler) ReviewLabel(c *gin.Context) {
	adminWallet := c.GetString("wallet_address")

	var req model.ReviewLabelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	labelsService := service.NewCrowdLabelsService()
	if err := labelsService.ReviewLabel(adminWallet, req.LabelID, req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}
```

- [ ] **Step 2: Add routes to main.go**

In `backend/main.go`, add after the `api.GET("/influencers", h.GetInfluencers)` line:

```go
		// Label routes
		api.POST("/labels/submit", middleware.JWTAuth(authService), h.SubmitLabel)
		api.GET("/labels/pending", middleware.JWTAuth(authService), middleware.AdminAuth(), h.GetPendingLabels)
		api.POST("/labels/review", middleware.JWTAuth(authService), middleware.AdminAuth(), h.ReviewLabel)
```

- [ ] **Step 3: Add crowd label fallback to labels.go**

In `backend/service/labels.go`, modify the `LookupAddress` function to accept a fallback:

```go
func LookupAddress(address string) *AddressLabel {
	label, ok := knownAddresses[strings.ToLower(address)]
	if !ok {
		return nil
	}
	return &label
}

// LookupAddressWithCrowd checks built-in labels first, then falls back to approved crowd labels.
func LookupAddressWithCrowd(address string) *AddressLabel {
	// Built-in labels take priority
	if label := LookupAddress(address); label != nil {
		return label
	}

	// Fallback to crowd labels
	crowdService := NewCrowdLabelsService()
	crowdLabel, err := crowdService.GetApprovedLabel(address)
	if err != nil || crowdLabel == nil {
		return nil
	}

	return &AddressLabel{
		Tag:  crowdLabel.Tag,
		Name: crowdLabel.Name,
	}
}
```

- [ ] **Step 4: Verify compilation**

Run: `cd backend && go build ./...`
Expected: No errors

- [ ] **Step 5: Commit**

```bash
git add backend/handler/scan.go backend/main.go backend/service/labels.go
git commit -m "feat: add label submit/review endpoints and crowd label fallback"
```

---

## Task 7: Address Labels — Frontend

**Files:**
- Modify: `frontend/src/types/index.ts`
- Modify: `frontend/src/api/client.ts`
- Modify: `frontend/src/components/NodeContextMenu.tsx`

- [ ] **Step 1: Add types**

Add to `frontend/src/types/index.ts`:

```typescript
// Crowd Labels types
export interface CrowdLabel {
  id: string;
  address: string;
  name: string;
  tag: string;
  submitted_by: string;
  status: string;
  created_at: string;
}
```

- [ ] **Step 2: Add API function**

Add to `frontend/src/api/client.ts`:

```typescript
export async function submitLabel(address: string, name: string, tag: string): Promise<void> {
  await post('/labels/submit', { address, name, tag });
}
```

- [ ] **Step 3: Add submit label to NodeContextMenu**

In `frontend/src/components/NodeContextMenu.tsx`:

Add import at top:
```tsx
import { submitLabel } from '../api/client';
```

Add new props to the interface:
```tsx
interface NodeContextMenuProps {
  x: number;
  y: number;
  nodeId: string;
  isMarked: boolean;
  isCenter: boolean;
  currentName: string;
  isAuthenticated: boolean;
  onMark: () => void;
  onRename: (name: string) => void;
  onShowTransactions: () => void;
  onClose: () => void;
}
```

Add state for label submission inside the component:
```tsx
  const [submittingLabel, setSubmittingLabel] = useState(false);
  const [labelName, setLabelName] = useState('');
  const [labelTag, setLabelTag] = useState('exchange');
  const [labelSubmitted, setLabelSubmitted] = useState(false);
```

Add label submission UI after the Etherscan link, before the closing `</>` of the non-renaming branch. Only show when `isAuthenticated`:

```tsx
          {isAuthenticated && !labelSubmitted && (
            <>
              <div className="border-t border-gray-700 my-1" />
              {submittingLabel ? (
                <div className="px-2 py-2 space-y-1.5">
                  <input
                    type="text"
                    value={labelName}
                    onChange={(e) => setLabelName(e.target.value)}
                    placeholder="標籤名稱..."
                    className="w-full px-2 py-1.5 bg-gray-900 border border-gray-600 rounded text-sm text-white placeholder-gray-500 focus:outline-none focus:border-indigo-500"
                  />
                  <select
                    value={labelTag}
                    onChange={(e) => setLabelTag(e.target.value)}
                    className="w-full px-2 py-1.5 bg-gray-900 border border-gray-600 rounded text-sm text-white focus:outline-none focus:border-indigo-500"
                  >
                    <option value="exchange">Exchange</option>
                    <option value="bridge">Bridge</option>
                    <option value="defi">DeFi</option>
                    <option value="nft">NFT</option>
                    <option value="other">Other</option>
                  </select>
                  <button
                    onClick={async () => {
                      if (!labelName.trim()) return;
                      try {
                        await submitLabel(nodeId, labelName.trim(), labelTag);
                        setLabelSubmitted(true);
                      } catch {}
                    }}
                    className="w-full px-2 py-1 bg-indigo-600 text-white text-xs rounded hover:bg-indigo-500 transition-colors"
                  >
                    提交
                  </button>
                </div>
              ) : (
                <button
                  onClick={() => setSubmittingLabel(true)}
                  className="w-full text-left px-3 py-2 text-sm text-gray-200 hover:bg-gray-700 transition-colors flex items-center gap-2"
                >
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" className="text-gray-400">
                    <path d="M20.59 13.41l-7.17 7.17a2 2 0 01-2.83 0L2 12V2h10l8.59 8.59a2 2 0 010 2.82z" />
                    <line x1="7" y1="7" x2="7.01" y2="7" />
                  </svg>
                  提交標籤
                </button>
              )}
            </>
          )}
          {labelSubmitted && (
            <div className="px-3 py-2 text-xs text-green-400">標籤已提交審核</div>
          )}
```

Also update the destructured props in the component function signature to include `isAuthenticated`.

- [ ] **Step 4: Update App.tsx to pass isAuthenticated to NodeContextMenu**

Find where `<NodeContextMenu` is rendered in App.tsx and add `isAuthenticated={isAuthenticated}` prop.

- [ ] **Step 5: Run type check**

Run: `cd frontend && npx tsc --noEmit`
Expected: No errors

- [ ] **Step 6: Commit**

```bash
git add frontend/src/types/index.ts frontend/src/api/client.ts frontend/src/components/NodeContextMenu.tsx frontend/src/App.tsx
git commit -m "feat: add label submission UI in graph node context menu"
```

---

## Task 8: Portfolio — Backend Price Service

**Files:**
- Create: `backend/service/price.go`
- Create: `backend/service/price_test.go`

- [ ] **Step 1: Write price cache test**

Create `backend/service/price_test.go`:

```go
package service

import (
	"testing"
	"time"
)

func TestPriceCache(t *testing.T) {
	cache := &priceCache{
		prices: map[string]float64{"ethereum": 3000.0, "matic-network": 0.5},
		expiry: time.Now().Add(60 * time.Second),
	}

	if cache.isExpired() {
		t.Error("cache should not be expired")
	}

	cache.expiry = time.Now().Add(-1 * time.Second)
	if !cache.isExpired() {
		t.Error("cache should be expired")
	}
}

func TestCoinGeckoIDMapping(t *testing.T) {
	mapping := coinGeckoIDs()
	if mapping["ETH"] != "ethereum" {
		t.Errorf("expected ETH -> ethereum, got %s", mapping["ETH"])
	}
	if mapping["BNB"] != "binancecoin" {
		t.Errorf("expected BNB -> binancecoin, got %s", mapping["BNB"])
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test ./service/ -run "TestPriceCache|TestCoinGeckoIDMapping" -v`
Expected: FAIL

- [ ] **Step 3: Create price.go**

Create `backend/service/price.go`:

```go
package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type priceCache struct {
	prices map[string]float64
	expiry time.Time
}

func (c *priceCache) isExpired() bool {
	return time.Now().After(c.expiry)
}

type PriceService struct {
	mu    sync.RWMutex
	cache *priceCache
}

func NewPriceService() *PriceService {
	return &PriceService{}
}

func coinGeckoIDs() map[string]string {
	return map[string]string{
		"ETH":  "ethereum",
		"MATIC": "matic-network",
		"BNB":  "binancecoin",
		"AVAX": "avalanche-2",
		"FTM":  "fantom",
		"CRO":  "crypto-com-chain",
	}
}

// GetPrices returns USD prices for native tokens. Uses cached values if fresh.
func (s *PriceService) GetPrices() (map[string]float64, error) {
	s.mu.RLock()
	if s.cache != nil && !s.cache.isExpired() {
		prices := s.cache.prices
		s.mu.RUnlock()
		return prices, nil
	}
	s.mu.RUnlock()

	// Fetch fresh prices
	mapping := coinGeckoIDs()
	ids := make([]string, 0, len(mapping))
	for _, id := range mapping {
		ids = append(ids, id)
	}

	url := fmt.Sprintf("https://api.coingecko.com/api/v3/simple/price?ids=%s&vs_currencies=usd", strings.Join(ids, ","))

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch prices: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Parse: {"ethereum":{"usd":3000},"matic-network":{"usd":0.5},...}
	var raw map[string]map[string]float64
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse prices: %w", err)
	}

	prices := make(map[string]float64)
	for symbol, geckoID := range mapping {
		if data, ok := raw[geckoID]; ok {
			prices[symbol] = data["usd"]
		}
	}

	// Cache for 60 seconds
	s.mu.Lock()
	s.cache = &priceCache{
		prices: prices,
		expiry: time.Now().Add(60 * time.Second),
	}
	s.mu.Unlock()

	return prices, nil
}
```

- [ ] **Step 4: Run tests**

Run: `cd backend && go test ./service/ -run "TestPriceCache|TestCoinGeckoIDMapping" -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add backend/service/price.go backend/service/price_test.go
git commit -m "feat: add CoinGecko price service with 60s cache"
```

---

## Task 9: Portfolio — Backend Service + Handler + Routes

**Files:**
- Create: `backend/service/portfolio.go`
- Modify: `backend/model/types.go` — Add portfolio types
- Modify: `backend/handler/scan.go` — Add portfolio handler
- Modify: `backend/service/user.go` — Add portfolio address CRUD
- Modify: `backend/handler/user.go` — Add portfolio address handlers
- Modify: `backend/db/mongo.go` — Add collection + index
- Modify: `backend/main.go` — Add routes

- [ ] **Step 1: Add model types**

Add to `backend/model/types.go`:

```go
// Portfolio types

type PortfolioRequest struct {
	Addresses []string `json:"addresses" binding:"required"`
}

type PortfolioEntry struct {
	Address    string         `json:"address"`
	Chain      string         `json:"chain"`
	EthBalance string         `json:"eth_balance"`
	Tokens     []TokenBalance `json:"tokens"`
	USDValue   float64        `json:"usd_value"`
}

type PortfolioResponse struct {
	Entries       []PortfolioEntry `json:"entries"`
	TotalUSDValue float64          `json:"total_usd_value"`
}

type PortfolioAddress struct {
	ID            string `json:"id" bson:"_id,omitempty"`
	WalletAddress string `json:"wallet_address" bson:"wallet_address"`
	Address       string `json:"address" bson:"address"`
	Label         string `json:"label" bson:"label"`
	CreatedAt     string `json:"created_at" bson:"created_at"`
}

type AddPortfolioAddressRequest struct {
	Address string `json:"address" binding:"required"`
	Label   string `json:"label"`
}

type PortfolioAddressesResponse struct {
	Addresses []PortfolioAddress `json:"addresses"`
}
```

- [ ] **Step 2: Add DB collection + index**

In `backend/db/mongo.go`, add to `ensureIndexes()`:

```go
	// Unique compound index on portfolio_addresses {wallet_address, address}
	_, err = database.Collection("portfolio_addresses").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "wallet_address", Value: 1}, {Key: "address", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return fmt.Errorf("portfolio_addresses compound index: %w", err)
	}
```

Add collection accessor:

```go
func PortfolioAddresses() *mongo.Collection {
	return database.Collection("portfolio_addresses")
}
```

- [ ] **Step 3: Create portfolio.go**

Create `backend/service/portfolio.go`:

```go
package service

import (
	"eth-sweeper/model"
	"strconv"
	"strings"
	"sync"
)

type PortfolioService struct {
	factory *ClientFactory
	price   *PriceService
}

func NewPortfolioService(factory *ClientFactory, price *PriceService) *PortfolioService {
	return &PortfolioService{factory: factory, price: price}
}

func (s *PortfolioService) GetPortfolio(addresses []string) (*model.PortfolioResponse, error) {
	prices, err := s.price.GetPrices()
	if err != nil {
		prices = make(map[string]float64) // proceed without prices
	}

	chains := GetSupportedChains()

	type result struct {
		entry model.PortfolioEntry
		err   error
	}

	var mu sync.Mutex
	var wg sync.WaitGroup
	var entries []model.PortfolioEntry

	for _, addr := range addresses {
		for _, chain := range chains {
			wg.Add(1)
			go func(addr string, chain ChainInfo) {
				defer wg.Done()

				client := s.factory.GetClientOrDefault(chain.Name)
				balance, fetchErr := client.GetBalance(strings.ToLower(addr))
				if fetchErr != nil {
					return
				}

				ethBal, _ := strconv.ParseFloat(balance.EthBalance, 64)
				usdVal := ethBal * prices[chain.NativeToken]

				entry := model.PortfolioEntry{
					Address:    addr,
					Chain:      chain.Name,
					EthBalance: balance.EthBalance,
					Tokens:     balance.Tokens,
					USDValue:   usdVal,
				}

				mu.Lock()
				entries = append(entries, entry)
				mu.Unlock()
			}(addr, chain)
		}
	}

	wg.Wait()

	totalUSD := 0.0
	for _, e := range entries {
		totalUSD += e.USDValue
	}

	return &model.PortfolioResponse{
		Entries:       entries,
		TotalUSDValue: totalUSD,
	}, nil
}
```

- [ ] **Step 4: Add portfolio address CRUD to user.go**

Add to `backend/service/user.go`:

```go
// Portfolio Addresses

func (s *UserService) GetPortfolioAddresses(walletAddress string) ([]model.PortfolioAddress, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := db.PortfolioAddresses().Find(ctx, bson.M{"wallet_address": walletAddress})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var addresses []model.PortfolioAddress
	if err := cursor.All(ctx, &addresses); err != nil {
		return nil, err
	}
	return addresses, nil
}

func (s *UserService) AddPortfolioAddress(walletAddress, address, label string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Check max 20
	count, err := db.PortfolioAddresses().CountDocuments(ctx, bson.M{"wallet_address": walletAddress})
	if err != nil {
		return err
	}
	if count >= 20 {
		return fmt.Errorf("maximum 20 portfolio addresses allowed")
	}

	_, err = db.PortfolioAddresses().InsertOne(ctx, model.PortfolioAddress{
		WalletAddress: walletAddress,
		Address:       strings.ToLower(address),
		Label:         label,
		CreatedAt:     time.Now().UTC().Format(time.RFC3339),
	})
	return err
}

func (s *UserService) DeletePortfolioAddress(walletAddress, address string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := db.PortfolioAddresses().DeleteOne(ctx, bson.M{"wallet_address": walletAddress, "address": strings.ToLower(address)})
	return err
}
```

Add `"strings"` to the import if not already there.

- [ ] **Step 5: Add handlers to handler/user.go and handler/scan.go**

Add to `backend/handler/user.go`:

```go
func (h *UserHandler) GetPortfolioAddresses(c *gin.Context) {
	walletAddress := c.GetString("wallet_address")

	addresses, err := h.userService.GetPortfolioAddresses(walletAddress)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch portfolio addresses: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.PortfolioAddressesResponse{Addresses: addresses})
}

func (h *UserHandler) AddPortfolioAddress(c *gin.Context) {
	walletAddress := c.GetString("wallet_address")

	var req model.AddPortfolioAddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	if err := h.userService.AddPortfolioAddress(walletAddress, req.Address, req.Label); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *UserHandler) DeletePortfolioAddress(c *gin.Context) {
	walletAddress := c.GetString("wallet_address")

	var req struct {
		Address string `json:"address" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	if err := h.userService.DeletePortfolioAddress(walletAddress, req.Address); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}
```

Add portfolio handler to `backend/handler/scan.go`:

```go
// POST /api/portfolio — 投資組合總覽
func (h *Handler) GetPortfolio(c *gin.Context) {
	var req model.PortfolioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	if len(req.Addresses) == 0 || len(req.Addresses) > 20 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Provide 1-20 addresses"})
		return
	}

	priceService := service.NewPriceService()
	portfolioService := service.NewPortfolioService(h.clientFactory, priceService)
	resp, err := portfolioService.GetPortfolio(req.Addresses)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch portfolio: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}
```

- [ ] **Step 6: Add routes to main.go**

In `backend/main.go`, add after the labels routes:

```go
		// Portfolio
		api.POST("/portfolio", h.GetPortfolio)
```

Add inside the `user` group:

```go
			user.GET("/portfolio-addresses", uh.GetPortfolioAddresses)
			user.POST("/portfolio-addresses", uh.AddPortfolioAddress)
			user.DELETE("/portfolio-addresses", uh.DeletePortfolioAddress)
```

- [ ] **Step 7: Verify compilation**

Run: `cd backend && go build ./...`
Expected: No errors

- [ ] **Step 8: Commit**

```bash
git add backend/
git commit -m "feat: add portfolio service with multi-chain balance aggregation and USD prices"
```

---

## Task 10: Portfolio — Frontend

**Files:**
- Modify: `frontend/src/types/index.ts`
- Modify: `frontend/src/api/client.ts`
- Create: `frontend/src/components/PortfolioDashboard.tsx`
- Modify: `frontend/src/App.tsx`

- [ ] **Step 1: Add types**

Add to `frontend/src/types/index.ts`:

```typescript
// Portfolio types
export interface PortfolioEntry {
  address: string;
  chain: string;
  eth_balance: string;
  tokens: TokenBalance[];
  usd_value: number;
}

export interface PortfolioResponse {
  entries: PortfolioEntry[];
  total_usd_value: number;
}

export interface PortfolioAddress {
  id: string;
  wallet_address: string;
  address: string;
  label: string;
  created_at: string;
}

export interface PortfolioAddressesResponse {
  addresses: PortfolioAddress[];
}
```

- [ ] **Step 2: Add API functions**

Add to `frontend/src/api/client.ts` (add `PortfolioResponse, PortfolioAddressesResponse` to imports):

```typescript
export async function getPortfolio(addresses: string[]): Promise<PortfolioResponse> {
  return post<PortfolioResponse>('/portfolio', { addresses });
}

export async function getPortfolioAddresses(): Promise<PortfolioAddressesResponse> {
  return get<PortfolioAddressesResponse>('/user/portfolio-addresses');
}

export async function addPortfolioAddress(address: string, label: string): Promise<void> {
  await post('/user/portfolio-addresses', { address, label });
}

export async function deletePortfolioAddress(address: string): Promise<void> {
  await del('/user/portfolio-addresses', { address });
}
```

Note: The existing `del` function doesn't accept a body. Update it to accept an optional body parameter:

```typescript
async function del<T = void>(path: string, body?: unknown): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`, {
    method: 'DELETE',
    headers: headers(),
    body: body ? JSON.stringify(body) : undefined,
  });

  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: 'Unknown error' }));
    throw new Error(err.error || `HTTP ${res.status}`);
  }

  return res.json();
}
```

- [ ] **Step 3: Create PortfolioDashboard.tsx**

Create `frontend/src/components/PortfolioDashboard.tsx`:

```tsx
import { useState, useEffect, useCallback } from 'react';
import { PieChart, Pie, Cell, ResponsiveContainer, Tooltip } from 'recharts';
import {
  getPortfolio,
  getPortfolioAddresses,
  addPortfolioAddress,
  deletePortfolioAddress,
} from '../api/client';
import type { PortfolioEntry, PortfolioAddress } from '../types';

interface PortfolioDashboardProps {
  selectedChain: string;
}

const CHAIN_COLORS: Record<string, string> = {
  ethereum: '#627EEA',
  polygon: '#8247E5',
  arbitrum: '#28A0F0',
  optimism: '#FF0420',
  base: '#0052FF',
  bsc: '#F3BA2F',
  avalanche: '#E84142',
  fantom: '#1969FF',
  cronos: '#002D74',
};

export default function PortfolioDashboard({ selectedChain }: PortfolioDashboardProps) {
  const [savedAddresses, setSavedAddresses] = useState<PortfolioAddress[]>([]);
  const [entries, setEntries] = useState<PortfolioEntry[]>([]);
  const [totalUSD, setTotalUSD] = useState(0);
  const [loading, setLoading] = useState(false);
  const [newAddress, setNewAddress] = useState('');
  const [newLabel, setNewLabel] = useState('');
  const [expanded, setExpanded] = useState(true);

  const fetchSavedAddresses = useCallback(async () => {
    try {
      const resp = await getPortfolioAddresses();
      setSavedAddresses(resp.addresses || []);
    } catch {}
  }, []);

  const fetchPortfolio = useCallback(async (addresses: string[]) => {
    if (addresses.length === 0) {
      setEntries([]);
      setTotalUSD(0);
      return;
    }
    setLoading(true);
    try {
      const resp = await getPortfolio(addresses);
      setEntries(resp.entries || []);
      setTotalUSD(resp.total_usd_value);
    } catch {
      setEntries([]);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchSavedAddresses();
  }, [fetchSavedAddresses]);

  useEffect(() => {
    if (savedAddresses.length > 0) {
      fetchPortfolio(savedAddresses.map((a) => a.address));
    }
  }, [savedAddresses, fetchPortfolio]);

  const handleAdd = async () => {
    if (!newAddress || !/^0x[0-9a-fA-F]{40}$/.test(newAddress)) return;
    try {
      await addPortfolioAddress(newAddress, newLabel);
      setNewAddress('');
      setNewLabel('');
      fetchSavedAddresses();
    } catch {}
  };

  const handleRemove = async (address: string) => {
    try {
      await deletePortfolioAddress(address);
      fetchSavedAddresses();
    } catch {}
  };

  // Aggregate by chain for pie chart
  const chainTotals = entries.reduce<Record<string, number>>((acc, e) => {
    acc[e.chain] = (acc[e.chain] || 0) + e.usd_value;
    return acc;
  }, {});

  const pieData = Object.entries(chainTotals)
    .filter(([, v]) => v > 0)
    .map(([chain, value]) => ({ name: chain, value }));

  // Filter entries by selected chain
  const filteredEntries = selectedChain === 'all'
    ? entries
    : entries.filter((e) => e.chain === selectedChain);

  return (
    <div className="bg-gray-900 rounded-xl p-4 border border-gray-800">
      <button
        onClick={() => setExpanded(!expanded)}
        className="flex items-center justify-between w-full mb-3"
      >
        <h3 className="text-sm font-medium text-gray-300">投資組合</h3>
        <svg
          className={`w-4 h-4 text-gray-500 transition-transform ${expanded ? 'rotate-180' : ''}`}
          fill="none" viewBox="0 0 24 24" stroke="currentColor"
        >
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 9l-7 7-7-7" />
        </svg>
      </button>

      {expanded && (
        <>
          {/* Total value */}
          <div className="bg-gray-800/50 rounded-lg p-3 mb-3">
            <p className="text-xs text-gray-500 mb-1">總資產 (USD)</p>
            <p className="text-2xl font-bold text-white">
              ${totalUSD.toLocaleString(undefined, { maximumFractionDigits: 2 })}
            </p>
          </div>

          {/* Pie chart */}
          {pieData.length > 0 && (
            <div className="h-32 mb-3">
              <ResponsiveContainer width="100%" height="100%">
                <PieChart>
                  <Pie data={pieData} dataKey="value" nameKey="name" cx="50%" cy="50%" outerRadius={50} innerRadius={25}>
                    {pieData.map((entry) => (
                      <Cell key={entry.name} fill={CHAIN_COLORS[entry.name] || '#6366f1'} />
                    ))}
                  </Pie>
                  <Tooltip
                    contentStyle={{ backgroundColor: '#1f2937', border: '1px solid #374151', borderRadius: '8px', color: '#f3f4f6' }}
                    formatter={(value: number) => [`$${value.toFixed(2)}`, '']}
                  />
                </PieChart>
              </ResponsiveContainer>
            </div>
          )}

          {/* Add address */}
          <div className="flex gap-2 mb-3">
            <input
              type="text"
              placeholder="錢包地址 0x..."
              value={newAddress}
              onChange={(e) => setNewAddress(e.target.value)}
              className="flex-1 px-2 py-1.5 bg-gray-800 border border-gray-700 rounded-lg text-xs text-white placeholder-gray-500 focus:outline-none focus:border-indigo-500 font-mono"
            />
            <input
              type="text"
              placeholder="標籤"
              value={newLabel}
              onChange={(e) => setNewLabel(e.target.value)}
              className="w-20 px-2 py-1.5 bg-gray-800 border border-gray-700 rounded-lg text-xs text-white placeholder-gray-500 focus:outline-none focus:border-indigo-500"
            />
            <button
              onClick={handleAdd}
              className="px-3 py-1.5 bg-indigo-600 text-white text-xs rounded-lg hover:bg-indigo-500 transition-colors"
            >
              新增
            </button>
          </div>

          {/* Saved addresses */}
          {savedAddresses.length > 0 && (
            <div className="space-y-1 mb-3">
              {savedAddresses.map((a) => (
                <div key={a.address} className="flex items-center justify-between text-xs py-1 px-2 bg-gray-800/50 rounded">
                  <div className="flex items-center gap-2">
                    <span className="font-mono text-indigo-400">{a.address.slice(0, 8)}...{a.address.slice(-4)}</span>
                    {a.label && <span className="text-gray-500">{a.label}</span>}
                  </div>
                  <button
                    onClick={() => handleRemove(a.address)}
                    className="text-gray-600 hover:text-red-400 text-xs"
                  >
                    &times;
                  </button>
                </div>
              ))}
            </div>
          )}

          {/* Loading */}
          {loading && <p className="text-xs text-gray-500 text-center py-2">載入中...</p>}

          {/* Entries */}
          {filteredEntries.length > 0 && !loading && (
            <div className="max-h-48 overflow-y-auto space-y-1">
              {filteredEntries.map((e, i) => (
                <div key={`${e.address}-${e.chain}-${i}`} className="flex items-center justify-between text-xs py-1.5 px-2 bg-gray-800/30 rounded">
                  <div className="flex items-center gap-2">
                    <span className="text-gray-500 w-16">{e.chain}</span>
                    <span className="font-mono text-gray-400">{e.address.slice(0, 6)}...{e.address.slice(-4)}</span>
                  </div>
                  <div className="text-right">
                    <span className="text-gray-300">{e.eth_balance}</span>
                    <span className="text-gray-600 ml-2">${e.usd_value.toFixed(2)}</span>
                  </div>
                </div>
              ))}
            </div>
          )}

          {savedAddresses.length === 0 && (
            <p className="text-xs text-gray-500 text-center py-2">新增錢包地址以追蹤投資組合</p>
          )}
        </>
      )}
    </div>
  );
}
```

- [ ] **Step 4: Add to App.tsx**

Add import:
```tsx
import PortfolioDashboard from './components/PortfolioDashboard';
```

Add the dashboard after the AddressInput section, before results, only when authenticated:

```tsx
          {isAuthenticated && (
            <PortfolioDashboard selectedChain={selectedChain} />
          )}
```

- [ ] **Step 5: Run type check**

Run: `cd frontend && npx tsc --noEmit`
Expected: No errors

- [ ] **Step 6: Commit**

```bash
git add frontend/src/
git commit -m "feat: add multi-address portfolio dashboard with USD values and pie chart"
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
Expected: No errors

- [ ] **Step 4: Commit any fixes**

```bash
git add -A
git commit -m "chore: final Phase 6 integration fixes"
```
