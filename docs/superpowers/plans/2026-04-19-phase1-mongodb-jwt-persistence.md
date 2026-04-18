# Phase 1: MongoDB + JWT Auth + User Data Persistence

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add MongoDB for data persistence, JWT authentication for users, and migrate marks/names/history from localStorage to backend with localStorage as offline fallback.

**Architecture:** MongoDB stores users, marks, names, history. JWT middleware protects user-specific endpoints. Frontend checks auth state on load, syncs data from backend when logged in, falls back to localStorage when not.

**Tech Stack:** MongoDB v2 driver (already in go.mod), golang-jwt/jwt/v5, golang.org/x/crypto/bcrypt (already in go.mod), React Context for auth state.

---

## File Structure

### Backend (new files)
| File | Responsibility |
|------|---------------|
| `backend/db/mongo.go` | MongoDB connection, collection accessors |
| `backend/service/auth.go` | Register, login, JWT token generation/validation |
| `backend/handler/auth.go` | Auth HTTP handlers |
| `backend/middleware/jwt.go` | JWT middleware for protected routes |
| `backend/service/user.go` | CRUD for marks, names, history |
| `backend/handler/user.go` | User data HTTP handlers |

### Backend (modified files)
| File | Change |
|------|--------|
| `backend/main.go` | Init MongoDB, register auth/user routes |
| `backend/model/types.go` | Add User, auth, user data models |
| `backend/.env.sample` | Add MONGO_URI, JWT_SECRET |
| `backend/go.mod` | Add golang-jwt/jwt/v5 |

### Frontend (new files)
| File | Responsibility |
|------|---------------|
| `frontend/src/contexts/AuthContext.tsx` | Auth state provider |
| `frontend/src/components/AuthModal.tsx` | Login/register modal |

### Frontend (modified files)
| File | Change |
|------|--------|
| `frontend/src/types/index.ts` | Add auth types |
| `frontend/src/api/client.ts` | Add auth API + token header + user data API |
| `frontend/src/App.tsx` | Wrap with AuthProvider, sync data from backend |
| `frontend/src/main.tsx` | Wrap with AuthProvider |

### Infrastructure
| File | Change |
|------|--------|
| `docker-compose.yml` | Add MongoDB service |

---

### Task 1: MongoDB Connection

**Files:**
- Create: `backend/db/mongo.go`
- Modify: `backend/.env.sample`
- Modify: `backend/main.go`
- Modify: `docker-compose.yml`

- [ ] **Step 1: Add MongoDB to docker-compose.yml**

```yaml
services:
  mongo:
    image: mongo:7
    ports:
      - "27017:27017"
    volumes:
      - mongo-data:/data/db
    restart: unless-stopped

  backend:
    build: ./backend
    env_file: ./backend/.env
    ports:
      - "8080:8080"
    depends_on:
      - mongo
    restart: unless-stopped

  frontend:
    build: ./frontend
    ports:
      - "3000:80"
    depends_on:
      - backend
    restart: unless-stopped

volumes:
  mongo-data:
```

- [ ] **Step 2: Update .env.sample**

```
ETHERSCAN_API_KEY=your_etherscan_api_key_here
MONGO_URI=mongodb://localhost:27017/eth-sweeper
JWT_SECRET=your_jwt_secret_here_change_in_production
```

- [ ] **Step 3: Create backend/db/mongo.go**

```go
package db

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var client *mongo.Client
var database *mongo.Database

func Connect() error {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		uri = "mongodb://localhost:27017/eth-sweeper"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var err error
	client, err = mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		return fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		return fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	database = client.Database("eth-sweeper")
	log.Println("Connected to MongoDB")
	return nil
}

func Disconnect() {
	if client != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := client.Disconnect(ctx); err != nil {
			log.Println("Error disconnecting MongoDB:", err)
		}
	}
}

func Users() *mongo.Collection {
	return database.Collection("users")
}

func Marks() *mongo.Collection {
	return database.Collection("marks")
}

func Names() *mongo.Collection {
	return database.Collection("names")
}

func History() *mongo.Collection {
	return database.Collection("history")
}
```

- [ ] **Step 4: Update backend/main.go to init MongoDB**

Add MongoDB init after godotenv.Load and defer disconnect:

```go
package main

import (
	"eth-sweeper/db"
	"eth-sweeper/handler"
	"eth-sweeper/service"
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	if err := db.Connect(); err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	defer db.Disconnect()

	etherscanClient := service.NewEtherscanClient()
	graphService := service.NewGraphService(etherscanClient)
	h := handler.NewHandler(etherscanClient, graphService)

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	api := r.Group("/api")
	{
		api.POST("/scan", h.ScanAddress)
		api.POST("/graph", h.GetGraph)
		api.POST("/balance", h.GetBalance)

		// TODO: 待實作的 API
		api.POST("/resolve-ens", h.ResolveENS)
		api.POST("/export", h.ExportCSV)
		api.POST("/gas-analytics", h.GetGasAnalytics)
		api.POST("/token-approvals", h.GetTokenApprovals)
		api.POST("/risk-score", h.GetRiskScore)
		api.POST("/contract-decode", h.DecodeContract)
	}

	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
```

Note: `AllowHeaders` now includes `"Authorization"` for JWT.

- [ ] **Step 5: Update backend/.env with MongoDB URI**

Copy `.env.sample` values into your local `.env` file, adding `MONGO_URI` and `JWT_SECRET`.

- [ ] **Step 6: Test MongoDB connection**

Run: `cd backend && go run main.go`
Expected: "Connected to MongoDB" in logs, server starts on :8080.

- [ ] **Step 7: Commit**

```bash
git add backend/db/mongo.go backend/main.go backend/.env.sample docker-compose.yml
git commit -m "feat: add MongoDB connection and docker-compose service"
```

---

### Task 2: User Model and Auth Service

**Files:**
- Modify: `backend/model/types.go`
- Create: `backend/service/auth.go`

- [ ] **Step 1: Add auth models to backend/model/types.go**

Append to the end of the file:

```go
// Auth types

type User struct {
	ID        string `json:"id" bson:"_id,omitempty"`
	Email     string `json:"email" bson:"email"`
	Password  string `json:"-" bson:"password"`
	CreatedAt string `json:"created_at" bson:"created_at"`
}

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// User data types

type UserMark struct {
	ID      string `json:"id" bson:"_id,omitempty"`
	UserID  string `json:"user_id" bson:"user_id"`
	Address string `json:"address" bson:"address"`
}

type UserName struct {
	ID      string `json:"id" bson:"_id,omitempty"`
	UserID  string `json:"user_id" bson:"user_id"`
	Address string `json:"address" bson:"address"`
	Name    string `json:"name" bson:"name"`
}

type UserHistory struct {
	ID        string `json:"id" bson:"_id,omitempty"`
	UserID    string `json:"user_id" bson:"user_id"`
	Address   string `json:"address" bson:"address"`
	Timestamp int64  `json:"timestamp" bson:"timestamp"`
}

type UserMarksResponse struct {
	Marks []string `json:"marks"`
}

type UserNamesResponse struct {
	Names map[string]string `json:"names"`
}

type UserHistoryResponse struct {
	History []UserHistoryEntry `json:"history"`
}

type UserHistoryEntry struct {
	Address   string `json:"address"`
	Timestamp int64  `json:"timestamp"`
}

type SetMarkRequest struct {
	Address string `json:"address" binding:"required"`
	Marked  bool   `json:"marked"`
}

type SetNameRequest struct {
	Address string `json:"address" binding:"required"`
	Name    string `json:"name"`
}
```

- [ ] **Step 2: Create backend/service/auth.go**

```go
package service

import (
	"context"
	"errors"
	"eth-sweeper/db"
	"eth-sweeper/model"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	jwtSecret []byte
}

func NewAuthService() *AuthService {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret-change-in-production"
	}
	return &AuthService{jwtSecret: []byte(secret)}
}

func (s *AuthService) Register(email, password string) (*model.AuthResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var existing model.User
	err := db.Users().FindOne(ctx, bson.M{"email": email}).Decode(&existing)
	if err == nil {
		return nil, errors.New("email already registered")
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return nil, errors.New("database error: " + err.Error())
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password: " + err.Error())
	}

	user := model.User{
		Email:     email,
		Password:  string(hashed),
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}

	result, err := db.Users().InsertOne(ctx, user)
	if err != nil {
		return nil, errors.New("failed to create user: " + err.Error())
	}

	user.ID = result.InsertedID.(bson.ObjectID).Hex()
	user.Password = ""

	token, err := s.generateToken(user.ID)
	if err != nil {
		return nil, err
	}

	return &model.AuthResponse{Token: token, User: user}, nil
}

func (s *AuthService) Login(email, password string) (*model.AuthResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user model.User
	err := db.Users().FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, errors.New("invalid email or password")
	}
	if err != nil {
		return nil, errors.New("database error: " + err.Error())
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("invalid email or password")
	}

	token, err := s.generateToken(user.ID)
	if err != nil {
		return nil, err
	}

	user.Password = ""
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
		return "", errors.New("invalid token: " + err.Error())
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", errors.New("invalid token claims")
	}

	userID, ok := claims["user_id"].(string)
	if !ok {
		return "", errors.New("invalid user_id in token")
	}

	return userID, nil
}

func (s *AuthService) GetUserByID(userID string) (*model.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	oid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	var user model.User
	if err := db.Users().FindOne(ctx, bson.M{"_id": oid}).Decode(&user); err != nil {
		return nil, errors.New("user not found")
	}

	user.Password = ""
	return &user, nil
}

func (s *AuthService) generateToken(userID string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", errors.New("failed to generate token: " + err.Error())
	}

	return signed, nil
}
```

- [ ] **Step 3: Install JWT dependency**

Run: `cd backend && go get github.com/golang-jwt/jwt/v5`

- [ ] **Step 4: Verify it compiles**

Run: `cd backend && go build ./...`
Expected: No errors.

- [ ] **Step 5: Commit**

```bash
git add backend/model/types.go backend/service/auth.go backend/go.mod backend/go.sum
git commit -m "feat: add user model and auth service with JWT + bcrypt"
```

---

### Task 3: JWT Middleware

**Files:**
- Create: `backend/middleware/jwt.go`

- [ ] **Step 1: Create backend/middleware/jwt.go**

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

		userID, err := authService.ValidateToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		c.Set("user_id", userID)
		c.Next()
	}
}
```

- [ ] **Step 2: Verify it compiles**

Run: `cd backend && go build ./...`
Expected: No errors.

- [ ] **Step 3: Commit**

```bash
git add backend/middleware/jwt.go
git commit -m "feat: add JWT authentication middleware"
```

---

### Task 4: Auth Handlers

**Files:**
- Create: `backend/handler/auth.go`
- Modify: `backend/main.go`

- [ ] **Step 1: Create backend/handler/auth.go**

```go
package handler

import (
	"eth-sweeper/model"
	"eth-sweeper/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	resp, err := h.auth.Register(req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	resp, err := h.auth.Login(req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}

	user, err := h.auth.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}
```

- [ ] **Step 2: Update backend/main.go to register auth routes**

```go
package main

import (
	"eth-sweeper/db"
	"eth-sweeper/handler"
	"eth-sweeper/middleware"
	"eth-sweeper/service"
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	if err := db.Connect(); err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	defer db.Disconnect()

	etherscanClient := service.NewEtherscanClient()
	graphService := service.NewGraphService(etherscanClient)
	authService := service.NewAuthService()

	h := handler.NewHandler(etherscanClient, graphService)
	ah := handler.NewAuthHandler(authService)

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	api := r.Group("/api")
	{
		// Public routes
		api.POST("/scan", h.ScanAddress)
		api.POST("/graph", h.GetGraph)
		api.POST("/balance", h.GetBalance)

		// Auth routes
		api.POST("/auth/register", ah.Register)
		api.POST("/auth/login", ah.Login)
		api.GET("/auth/me", middleware.JWTAuth(authService), ah.Me)

		// TODO: 待實作的 API
		api.POST("/resolve-ens", h.ResolveENS)
		api.POST("/export", h.ExportCSV)
		api.POST("/gas-analytics", h.GetGasAnalytics)
		api.POST("/token-approvals", h.GetTokenApprovals)
		api.POST("/risk-score", h.GetRiskScore)
		api.POST("/contract-decode", h.DecodeContract)
	}

	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
```

- [ ] **Step 3: Verify it compiles**

Run: `cd backend && go build ./...`
Expected: No errors.

- [ ] **Step 4: Test auth endpoints manually**

Start MongoDB: `docker compose up mongo -d`
Start backend: `cd backend && go run main.go`

Register:
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"123456"}'
```
Expected: 201 with `{ "token": "...", "user": { "id": "...", "email": "test@example.com" } }`

Login:
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"123456"}'
```
Expected: 200 with token and user.

Me (use token from login response):
```bash
curl http://localhost:8080/api/auth/me \
  -H "Authorization: Bearer <TOKEN>"
```
Expected: 200 with user info.

- [ ] **Step 5: Commit**

```bash
git add backend/handler/auth.go backend/main.go
git commit -m "feat: add auth handlers and register routes"
```

---

### Task 5: User Data Service

**Files:**
- Create: `backend/service/user.go`

- [ ] **Step 1: Create backend/service/user.go**

```go
package service

import (
	"context"
	"eth-sweeper/db"
	"eth-sweeper/model"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type UserService struct{}

func NewUserService() *UserService {
	return &UserService{}
}

// Marks

func (s *UserService) GetMarks(userID string) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := db.Marks().Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var marks []model.UserMark
	if err := cursor.All(ctx, &marks); err != nil {
		return nil, err
	}

	addresses := make([]string, 0, len(marks))
	for _, m := range marks {
		addresses = append(addresses, m.Address)
	}
	return addresses, nil
}

func (s *UserService) SetMark(userID, address string, marked bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if marked {
		_, err := db.Marks().UpdateOne(
			ctx,
			bson.M{"user_id": userID, "address": address},
			bson.M{"$setOnInsert": bson.M{"user_id": userID, "address": address}},
			options.UpdateOne().SetUpsert(true),
		)
		return err
	}

	_, err := db.Marks().DeleteOne(ctx, bson.M{"user_id": userID, "address": address})
	return err
}

// Names

func (s *UserService) GetNames(userID string) (map[string]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := db.Names().Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var names []model.UserName
	if err := cursor.All(ctx, &names); err != nil {
		return nil, err
	}

	result := make(map[string]string, len(names))
	for _, n := range names {
		result[n.Address] = n.Name
	}
	return result, nil
}

func (s *UserService) SetName(userID, address, name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if name == "" {
		_, err := db.Names().DeleteOne(ctx, bson.M{"user_id": userID, "address": address})
		return err
	}

	_, err := db.Names().UpdateOne(
		ctx,
		bson.M{"user_id": userID, "address": address},
		bson.M{"$set": bson.M{"user_id": userID, "address": address, "name": name}},
		options.UpdateOne().SetUpsert(true),
	)
	return err
}

// History

func (s *UserService) GetHistory(userID string) ([]model.UserHistoryEntry, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	opts := options.Find().SetSort(bson.M{"timestamp": -1}).SetLimit(10)
	cursor, err := db.History().Find(ctx, bson.M{"user_id": userID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var entries []model.UserHistory
	if err := cursor.All(ctx, &entries); err != nil {
		return nil, err
	}

	result := make([]model.UserHistoryEntry, 0, len(entries))
	for _, e := range entries {
		result = append(result, model.UserHistoryEntry{
			Address:   e.Address,
			Timestamp: e.Timestamp,
		})
	}
	return result, nil
}

func (s *UserService) AddHistory(userID, address string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Remove existing entry for this address (dedup)
	_, _ = db.History().DeleteMany(ctx, bson.M{"user_id": userID, "address": address})

	_, err := db.History().InsertOne(ctx, model.UserHistory{
		UserID:    userID,
		Address:   address,
		Timestamp: time.Now().UnixMilli(),
	})
	return err
}
```

- [ ] **Step 2: Verify it compiles**

Run: `cd backend && go build ./...`
Expected: No errors.

- [ ] **Step 3: Commit**

```bash
git add backend/service/user.go
git commit -m "feat: add user data service for marks, names, history"
```

---

### Task 6: User Data Handlers and Routes

**Files:**
- Create: `backend/handler/user.go`
- Modify: `backend/main.go`

- [ ] **Step 1: Create backend/handler/user.go**

```go
package handler

import (
	"eth-sweeper/model"
	"eth-sweeper/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) GetMarks(c *gin.Context) {
	userID := c.GetString("user_id")

	marks, err := h.userService.GetMarks(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch marks: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.UserMarksResponse{Marks: marks})
}

func (h *UserHandler) SetMark(c *gin.Context) {
	userID := c.GetString("user_id")

	var req model.SetMarkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	if err := h.userService.SetMark(userID, req.Address, req.Marked); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update mark: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *UserHandler) GetNames(c *gin.Context) {
	userID := c.GetString("user_id")

	names, err := h.userService.GetNames(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch names: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.UserNamesResponse{Names: names})
}

func (h *UserHandler) SetName(c *gin.Context) {
	userID := c.GetString("user_id")

	var req model.SetNameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	if err := h.userService.SetName(userID, req.Address, req.Name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update name: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *UserHandler) GetHistory(c *gin.Context) {
	userID := c.GetString("user_id")

	history, err := h.userService.GetHistory(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch history: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.UserHistoryResponse{History: history})
}
```

- [ ] **Step 2: Update backend/main.go to add user routes**

Add after auth routes, inside the `api` group:

```go
		// User data routes (require auth)
		userService := service.NewUserService()
		uh := handler.NewUserHandler(userService)
		user := api.Group("/user", middleware.JWTAuth(authService))
		{
			user.GET("/marks", uh.GetMarks)
			user.POST("/marks", uh.SetMark)
			user.GET("/names", uh.GetNames)
			user.POST("/names", uh.SetName)
			user.GET("/history", uh.GetHistory)
		}
```

The full main.go should now be:

```go
package main

import (
	"eth-sweeper/db"
	"eth-sweeper/handler"
	"eth-sweeper/middleware"
	"eth-sweeper/service"
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	if err := db.Connect(); err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	defer db.Disconnect()

	etherscanClient := service.NewEtherscanClient()
	graphService := service.NewGraphService(etherscanClient)
	authService := service.NewAuthService()
	userService := service.NewUserService()

	h := handler.NewHandler(etherscanClient, graphService)
	ah := handler.NewAuthHandler(authService)
	uh := handler.NewUserHandler(userService)

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	api := r.Group("/api")
	{
		// Public routes
		api.POST("/scan", h.ScanAddress)
		api.POST("/graph", h.GetGraph)
		api.POST("/balance", h.GetBalance)

		// Auth routes
		api.POST("/auth/register", ah.Register)
		api.POST("/auth/login", ah.Login)
		api.GET("/auth/me", middleware.JWTAuth(authService), ah.Me)

		// User data routes (require auth)
		user := api.Group("/user", middleware.JWTAuth(authService))
		{
			user.GET("/marks", uh.GetMarks)
			user.POST("/marks", uh.SetMark)
			user.GET("/names", uh.GetNames)
			user.POST("/names", uh.SetName)
			user.GET("/history", uh.GetHistory)
		}

		// TODO: 待實作的 API
		api.POST("/resolve-ens", h.ResolveENS)
		api.POST("/export", h.ExportCSV)
		api.POST("/gas-analytics", h.GetGasAnalytics)
		api.POST("/token-approvals", h.GetTokenApprovals)
		api.POST("/risk-score", h.GetRiskScore)
		api.POST("/contract-decode", h.DecodeContract)
	}

	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
```

- [ ] **Step 3: Verify it compiles**

Run: `cd backend && go build ./...`
Expected: No errors.

- [ ] **Step 4: Test user data endpoints**

Register and get a token first, then:

```bash
TOKEN="<your_token>"

# Set a mark
curl -X POST http://localhost:8080/api/user/marks \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"address":"0xd8da6bf26964af9d7eed9e03e53415d37aa96045","marked":true}'

# Get marks
curl http://localhost:8080/api/user/marks \
  -H "Authorization: Bearer $TOKEN"

# Set a name
curl -X POST http://localhost:8080/api/user/names \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"address":"0xd8da6bf26964af9d7eed9e03e53415d37aa96045","name":"Vitalik"}'

# Get names
curl http://localhost:8080/api/user/names \
  -H "Authorization: Bearer $TOKEN"

# Get history
curl http://localhost:8080/api/user/history \
  -H "Authorization: Bearer $TOKEN"
```

- [ ] **Step 5: Commit**

```bash
git add backend/handler/user.go backend/main.go
git commit -m "feat: add user data handlers and protected routes"
```

---

### Task 7: Frontend Auth Types and API Client

**Files:**
- Modify: `frontend/src/types/index.ts`
- Modify: `frontend/src/api/client.ts`

- [ ] **Step 1: Add auth types to frontend/src/types/index.ts**

Append to end of file:

```typescript
// Auth types

export interface User {
  id: string;
  email: string;
  created_at: string;
}

export interface AuthResponse {
  token: string;
  user: User;
}

export interface UserMarksResponse {
  marks: string[];
}

export interface UserNamesResponse {
  names: Record<string, string>;
}

export interface UserHistoryEntry {
  address: string;
  timestamp: number;
}

export interface UserHistoryResponse {
  history: UserHistoryEntry[];
}
```

- [ ] **Step 2: Update frontend/src/api/client.ts with auth and user data API**

Replace the entire file:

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
} from '../types';

const BASE_URL = '/api';

let authToken: string | null = localStorage.getItem('eth-sweeper-token');

export function setAuthToken(token: string | null) {
  authToken = token;
  if (token) {
    localStorage.setItem('eth-sweeper-token', token);
  } else {
    localStorage.removeItem('eth-sweeper-token');
  }
}

export function getAuthToken(): string | null {
  return authToken;
}

function headers(): Record<string, string> {
  const h: Record<string, string> = { 'Content-Type': 'application/json' };
  if (authToken) {
    h['Authorization'] = `Bearer ${authToken}`;
  }
  return h;
}

async function post<T>(path: string, body: unknown): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`, {
    method: 'POST',
    headers: headers(),
    body: JSON.stringify(body),
  });

  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: 'Unknown error' }));
    throw new Error(err.error || `HTTP ${res.status}`);
  }

  return res.json();
}

async function get<T>(path: string): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`, {
    method: 'GET',
    headers: headers(),
  });

  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: 'Unknown error' }));
    throw new Error(err.error || `HTTP ${res.status}`);
  }

  return res.json();
}

// Public API

export async function scanAddress(req: ScanRequest): Promise<ScanResponse> {
  return post<ScanResponse>('/scan', req);
}

export async function getGraph(req: GraphRequest): Promise<GraphResponse> {
  return post<GraphResponse>('/graph', req);
}

export async function getBalance(address: string): Promise<BalanceResponse> {
  return post<BalanceResponse>('/balance', { address });
}

// Auth API

export async function register(email: string, password: string): Promise<AuthResponse> {
  return post<AuthResponse>('/auth/register', { email, password });
}

export async function login(email: string, password: string): Promise<AuthResponse> {
  return post<AuthResponse>('/auth/login', { email, password });
}

export async function getMe(): Promise<AuthResponse['user']> {
  return get<AuthResponse['user']>('/auth/me');
}

// User data API (require auth)

export async function getUserMarks(): Promise<UserMarksResponse> {
  return get<UserMarksResponse>('/user/marks');
}

export async function setUserMark(address: string, marked: boolean): Promise<void> {
  await post('/user/marks', { address, marked });
}

export async function getUserNames(): Promise<UserNamesResponse> {
  return get<UserNamesResponse>('/user/names');
}

export async function setUserName(address: string, name: string): Promise<void> {
  await post('/user/names', { address, name });
}

export async function getUserHistory(): Promise<UserHistoryResponse> {
  return get<UserHistoryResponse>('/user/history');
}

// TODO: 待實作的 API

export async function resolveENS(name: string): Promise<{ address: string }> {
  return post('/resolve-ens', { name });
}

export async function exportCSV(address: string): Promise<Blob> {
  const res = await fetch(`${BASE_URL}/export`, {
    method: 'POST',
    headers: headers(),
    body: JSON.stringify({ address }),
  });
  return res.blob();
}

export async function getGasAnalytics(address: string): Promise<unknown> {
  return post('/gas-analytics', { address });
}

export async function getTokenApprovals(address: string): Promise<unknown> {
  return post('/token-approvals', { address });
}

export async function getRiskScore(address: string): Promise<unknown> {
  return post('/risk-score', { address });
}

export async function decodeContract(txHash: string): Promise<unknown> {
  return post('/contract-decode', { tx_hash: txHash });
}
```

- [ ] **Step 3: Verify frontend compiles**

Run: `cd frontend && npx tsc --noEmit`
Expected: No type errors.

- [ ] **Step 4: Commit**

```bash
git add frontend/src/types/index.ts frontend/src/api/client.ts
git commit -m "feat: add auth types and API client functions"
```

---

### Task 8: Frontend Auth Context

**Files:**
- Create: `frontend/src/contexts/AuthContext.tsx`

- [ ] **Step 1: Create frontend/src/contexts/AuthContext.tsx**

```tsx
import { createContext, useContext, useState, useEffect, useCallback, type ReactNode } from 'react';
import type { User } from '../types';
import {
  login as apiLogin,
  register as apiRegister,
  getMe,
  setAuthToken,
  getAuthToken,
} from '../api/client';

interface AuthContextType {
  user: User | null;
  loading: boolean;
  login: (email: string, password: string) => Promise<void>;
  register: (email: string, password: string) => Promise<void>;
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

  const login = useCallback(async (email: string, password: string) => {
    const resp = await apiLogin(email, password);
    setAuthToken(resp.token);
    setUser(resp.user);
  }, []);

  const register = useCallback(async (email: string, password: string) => {
    const resp = await apiRegister(email, password);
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
        login,
        register,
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

- [ ] **Step 2: Verify it compiles**

Run: `cd frontend && npx tsc --noEmit`
Expected: No errors.

- [ ] **Step 3: Commit**

```bash
git add frontend/src/contexts/AuthContext.tsx
git commit -m "feat: add AuthContext provider with login/register/logout"
```

---

### Task 9: Frontend Auth Modal

**Files:**
- Create: `frontend/src/components/AuthModal.tsx`

- [ ] **Step 1: Create frontend/src/components/AuthModal.tsx**

```tsx
import { useState } from 'react';
import { useAuth } from '../contexts/AuthContext';

interface AuthModalProps {
  onClose: () => void;
}

export default function AuthModal({ onClose }: AuthModalProps) {
  const [mode, setMode] = useState<'login' | 'register'>('login');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const { login, register } = useAuth();

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);

    try {
      if (mode === 'login') {
        await login(email, password);
      } else {
        await register(email, password);
      }
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error');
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
          <h2 className="text-lg font-semibold text-white">
            {mode === 'login' ? '登入' : '註冊'}
          </h2>
          <button onClick={onClose} className="text-gray-500 hover:text-white text-xl">&times;</button>
        </div>

        <form onSubmit={handleSubmit} className="space-y-3">
          <input
            type="email"
            placeholder="Email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
            className="w-full px-3 py-2 bg-gray-800 border border-gray-700 rounded-lg text-white placeholder-gray-500 focus:outline-none focus:border-indigo-500"
          />
          <input
            type="password"
            placeholder="密碼（至少 6 碼）"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
            minLength={6}
            className="w-full px-3 py-2 bg-gray-800 border border-gray-700 rounded-lg text-white placeholder-gray-500 focus:outline-none focus:border-indigo-500"
          />

          {error && (
            <p className="text-red-400 text-sm">{error}</p>
          )}

          <button
            type="submit"
            disabled={loading}
            className="w-full py-2 bg-indigo-600 text-white rounded-lg hover:bg-indigo-500 disabled:opacity-50 transition-colors"
          >
            {loading ? '處理中...' : mode === 'login' ? '登入' : '註冊'}
          </button>
        </form>

        <p className="text-center text-sm text-gray-400">
          {mode === 'login' ? (
            <>還沒有帳號？<button onClick={() => setMode('register')} className="text-indigo-400 hover:underline">註冊</button></>
          ) : (
            <>已有帳號？<button onClick={() => setMode('login')} className="text-indigo-400 hover:underline">登入</button></>
          )}
        </p>
      </div>
    </div>
  );
}
```

- [ ] **Step 2: Verify it compiles**

Run: `cd frontend && npx tsc --noEmit`
Expected: No errors.

- [ ] **Step 3: Commit**

```bash
git add frontend/src/components/AuthModal.tsx
git commit -m "feat: add login/register modal component"
```

---

### Task 10: Integrate Auth into App and Sync User Data

**Files:**
- Modify: `frontend/src/main.tsx`
- Modify: `frontend/src/App.tsx`

- [ ] **Step 1: Wrap App with AuthProvider in main.tsx**

Replace `frontend/src/main.tsx`:

```tsx
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { AuthProvider } from './contexts/AuthContext';
import App from './App';
import './index.css';

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <AuthProvider>
      <App />
    </AuthProvider>
  </StrictMode>,
);
```

- [ ] **Step 2: Update App.tsx to integrate auth and backend sync**

Replace the full `frontend/src/App.tsx`:

```tsx
import { useState, useCallback, useEffect } from 'react';
import AddressInput from './components/AddressInput';
import TransactionPanel from './components/TransactionPanel';
import GraphView from './components/GraphView';
import SearchHistory from './components/SearchHistory';
import MarkedAddresses from './components/MarkedAddresses';
import NodeContextMenu from './components/NodeContextMenu';
import BalanceCard from './components/BalanceCard';
import TransactionTimeline from './components/TransactionTimeline';
import SankeyChart from './components/SankeyChart';
import AuthModal from './components/AuthModal';
import { useAuth } from './contexts/AuthContext';
import {
  scanAddress,
  getGraph,
  getUserMarks,
  setUserMark,
  getUserNames,
  setUserName,
  getUserHistory,
} from './api/client';
import type { Transaction, GraphResponse } from './types';

const HISTORY_KEY = 'eth-sweeper-history';
const MARKS_KEY = 'eth-sweeper-marks';
const NAMES_KEY = 'eth-sweeper-names';
const MAX_HISTORY = 10;

interface HistoryEntry {
  address: string;
  timestamp: number;
}

interface ContextMenuState {
  x: number;
  y: number;
  nodeId: string;
}

function App() {
  const { user, isAuthenticated, logout, loading: authLoading } = useAuth();
  const [transactions, setTransactions] = useState<Transaction[]>([]);
  const [graphData, setGraphData] = useState<GraphResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [currentAddress, setCurrentAddress] = useState('');
  const [history, setHistory] = useState<HistoryEntry[]>([]);
  const [panelOpen, setPanelOpen] = useState(false);
  const [markedAddresses, setMarkedAddresses] = useState<Set<string>>(new Set());
  const [customNames, setCustomNames] = useState<Record<string, string>>({});
  const [contextMenu, setContextMenu] = useState<ContextMenuState | null>(null);
  const [filterAddress, setFilterAddress] = useState<string | undefined>();
  const [showAuthModal, setShowAuthModal] = useState(false);

  const scanFromUrl = useCallback((url?: string) => {
    const params = new URLSearchParams(url || window.location.search);
    const addr = params.get('address');
    if (addr && /^0x[0-9a-fA-F]{40}$/.test(addr)) {
      return addr;
    }
    return null;
  }, []);

  // Load data: from backend if authenticated, from localStorage otherwise
  useEffect(() => {
    if (authLoading) return;

    if (isAuthenticated) {
      // Sync from backend
      getUserMarks()
        .then((resp) => setMarkedAddresses(new Set(resp.marks)))
        .catch(() => {});
      getUserNames()
        .then((resp) => setCustomNames(resp.names))
        .catch(() => {});
      getUserHistory()
        .then((resp) => setHistory(resp.history.map((h) => ({ address: h.address, timestamp: h.timestamp }))))
        .catch(() => {});
    } else {
      // Fallback to localStorage
      try {
        const stored = localStorage.getItem(HISTORY_KEY);
        if (stored) setHistory(JSON.parse(stored));
      } catch { /* ignore */ }
      try {
        const stored = localStorage.getItem(MARKS_KEY);
        if (stored) setMarkedAddresses(new Set(JSON.parse(stored)));
      } catch { /* ignore */ }
      try {
        const stored = localStorage.getItem(NAMES_KEY);
        if (stored) setCustomNames(JSON.parse(stored));
      } catch { /* ignore */ }
    }

    const addrFromUrl = scanFromUrl();
    if (addrFromUrl) {
      handleScanInternal(addrFromUrl, false);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [authLoading, isAuthenticated]);

  useEffect(() => {
    const onPopState = () => {
      const addr = scanFromUrl();
      if (addr) {
        handleScanInternal(addr, false);
      }
    };
    window.addEventListener('popstate', onPopState);
    return () => window.removeEventListener('popstate', onPopState);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const saveMarks = useCallback((marks: Set<string>) => {
    setMarkedAddresses(marks);
    localStorage.setItem(MARKS_KEY, JSON.stringify([...marks]));
  }, []);

  const toggleMark = useCallback((address: string) => {
    setMarkedAddresses((prev) => {
      const next = new Set(prev);
      const willMark = !next.has(address);
      if (willMark) {
        next.add(address);
      } else {
        next.delete(address);
      }
      localStorage.setItem(MARKS_KEY, JSON.stringify([...next]));
      if (isAuthenticated) {
        setUserMark(address, willMark).catch(() => {});
      }
      return next;
    });
  }, [isAuthenticated]);

  const setCustomNameFn = useCallback((address: string, name: string) => {
    setCustomNames((prev) => {
      const next = { ...prev };
      if (name) {
        next[address] = name;
      } else {
        delete next[address];
      }
      localStorage.setItem(NAMES_KEY, JSON.stringify(next));
      if (isAuthenticated) {
        setUserName(address, name).catch(() => {});
      }
      return next;
    });
  }, [isAuthenticated]);

  const saveHistory = useCallback((address: string) => {
    setHistory((prev) => {
      const entry: HistoryEntry = { address, timestamp: Date.now() };
      const updated = [entry, ...prev.filter((h) => h.address !== address)].slice(0, MAX_HISTORY);
      localStorage.setItem(HISTORY_KEY, JSON.stringify(updated));
      return updated;
    });
  }, []);

  const handleScanInternal = useCallback(
    async (address: string, pushHistory: boolean = true) => {
      setLoading(true);
      setError(null);
      setCurrentAddress(address);
      setTransactions([]);
      setGraphData(null);
      setPanelOpen(false);
      setContextMenu(null);
      saveHistory(address);

      if (pushHistory) {
        const url = `${window.location.pathname}?address=${address}`;
        window.history.pushState({ address }, '', url);
      }

      try {
        const scanResult = await scanAddress({ address, page_size: 1000 });
        setTransactions(scanResult.transactions);

        const graphResult = await getGraph({ address });
        setGraphData(graphResult);
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Unknown error');
      } finally {
        setLoading(false);
      }
    },
    [saveHistory],
  );

  const handleScan = useCallback(
    (address: string) => {
      handleScanInternal(address, true);
    },
    [handleScanInternal],
  );

  const handleNodeClick = useCallback(
    (address: string) => {
      handleScanInternal(address, true);
    },
    [handleScanInternal],
  );

  const hasResults = !loading && (transactions.length > 0 || graphData);

  return (
    <div className="min-h-screen bg-gray-950 text-gray-100 flex flex-col">
      <div className="flex-1 flex flex-col">
        {/* Top section */}
        <div className="max-w-7xl w-full mx-auto px-4 pt-8 pb-4 space-y-6">
          {/* Header */}
          <div className="text-center space-y-3">
            <div className="flex items-center justify-center gap-3">
              <svg width="40" height="40" viewBox="0 0 256 417" xmlns="http://www.w3.org/2000/svg" className="shrink-0">
                <path fill="#8C8C8C" d="M127.961 0l-2.795 9.5v275.668l2.795 2.79 127.962-75.638z" />
                <path fill="#fff" d="M127.962 0L0 212.32l127.962 75.639V154.158z" />
                <path fill="#8C8C8C" d="M127.961 312.187l-1.575 1.92v98.199l1.575 4.601L256 236.587z" />
                <path fill="#fff" d="M127.962 416.905v-104.72L0 236.585z" />
                <path fill="#6366f1" d="M127.961 287.958l127.96-75.637-127.96-58.162z" />
                <path fill="#818cf8" d="M0 212.32l127.96 75.638v-133.8z" />
              </svg>
              <h1 className="text-3xl font-bold text-white tracking-tight">ETH Sweeper</h1>
            </div>
            <p className="text-gray-400">掃描任意 Ethereum 錢包地址，查看交易紀錄與地址關係圖</p>

            {/* Auth bar */}
            <div className="flex justify-center gap-2 text-sm">
              {isAuthenticated ? (
                <>
                  <span className="text-gray-400">{user?.email}</span>
                  <button onClick={logout} className="text-indigo-400 hover:underline">登出</button>
                </>
              ) : (
                <button
                  onClick={() => setShowAuthModal(true)}
                  className="text-indigo-400 hover:underline"
                >
                  登入 / 註冊
                </button>
              )}
            </div>
          </div>

          {/* Input */}
          <div className="bg-gray-900 rounded-xl p-6 border border-gray-800">
            <AddressInput onScan={handleScan} loading={loading} initialAddress={currentAddress} />
          </div>

          {/* Current address indicator + buttons */}
          {currentAddress && !loading && (
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2 text-sm text-gray-400">
                <span>目前查看：</span>
                <span className="font-mono text-indigo-400">{currentAddress}</span>
                <a
                  href={`https://etherscan.io/address/${currentAddress}`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-gray-500 hover:text-white transition-colors"
                >
                  Etherscan ↗
                </a>
              </div>
              {transactions.length > 0 && (
                <button
                  onClick={() => setPanelOpen(!panelOpen)}
                  className="flex items-center gap-1.5 px-3 py-1.5 text-sm bg-gray-800 text-gray-300 rounded-lg hover:bg-gray-700 border border-gray-700 transition-colors"
                >
                  <span>{panelOpen ? '隱藏' : '顯示'}交易列表</span>
                  <span className="text-xs text-gray-500">({transactions.length})</span>
                </button>
              )}
            </div>
          )}

          {/* Balance + Charts */}
          {currentAddress && !loading && hasResults && (
            <>
              <BalanceCard address={currentAddress} />
              <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
                <TransactionTimeline transactions={transactions} centerAddress={currentAddress} />
                <SankeyChart transactions={transactions} centerAddress={currentAddress} />
              </div>
            </>
          )}

          {/* Marked Addresses */}
          {markedAddresses.size > 0 && (
            <MarkedAddresses
              addresses={markedAddresses}
              customNames={customNames}
              onNavigate={handleScan}
              onRemove={toggleMark}
              onClearAll={() => saveMarks(new Set())}
            />
          )}

          {/* Search History */}
          {!hasResults && !loading && history.length > 0 && (
            <SearchHistory
              history={history}
              onSelect={(addr) => handleScan(addr)}
              onClear={() => {
                setHistory([]);
                localStorage.removeItem(HISTORY_KEY);
              }}
            />
          )}

          {/* Error */}
          {error && (
            <div className="px-4 py-3 bg-red-900/30 border border-red-700 rounded-lg text-red-400 text-sm">{error}</div>
          )}

          {/* Loading */}
          {loading && (
            <div className="flex items-center justify-center py-12">
              <div className="flex items-center gap-3 text-gray-400">
                <svg className="animate-spin h-5 w-5" viewBox="0 0 24 24" fill="none">
                  <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" />
                  <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
                </svg>
                正在掃描交易資料，請稍候...
              </div>
            </div>
          )}
        </div>

        {/* Graph + Side Panel */}
        {hasResults && (
          <div className="flex-1 flex relative px-4 pb-4 max-w-7xl w-full mx-auto">
            <div className={`flex-1 transition-all duration-300 ${panelOpen ? 'mr-[420px]' : ''}`}>
              <div className="bg-gray-900 rounded-xl p-6 border border-gray-800 h-full">
                <GraphView
                  data={graphData}
                  onNodeClick={handleNodeClick}
                  onNodeRightClick={(nodeId, x, y) => setContextMenu({ nodeId, x, y })}
                  markedAddresses={markedAddresses}
                  customNames={customNames}
                />
              </div>
            </div>

            <TransactionPanel
              open={panelOpen}
              transactions={transactions}
              centerAddress={currentAddress}
              filterAddress={filterAddress}
              onClose={() => {
                setPanelOpen(false);
                setFilterAddress(undefined);
              }}
              onClearFilter={() => setFilterAddress(undefined)}
            />
          </div>
        )}
      </div>

      {/* Context Menu */}
      {contextMenu && (
        <NodeContextMenu
          x={contextMenu.x}
          y={contextMenu.y}
          nodeId={contextMenu.nodeId}
          isMarked={markedAddresses.has(contextMenu.nodeId)}
          isCenter={contextMenu.nodeId.toLowerCase() === currentAddress.toLowerCase()}
          currentName={customNames[contextMenu.nodeId] || ''}
          onMark={() => toggleMark(contextMenu.nodeId)}
          onRename={(name) => setCustomNameFn(contextMenu.nodeId, name)}
          onShowTransactions={() => {
            setFilterAddress(contextMenu.nodeId);
            setPanelOpen(true);
          }}
          onClose={() => setContextMenu(null)}
        />
      )}

      {/* Auth Modal */}
      {showAuthModal && <AuthModal onClose={() => setShowAuthModal(false)} />}

      {/* Footer */}
      <footer className="border-t border-gray-800 bg-gray-900/50 mt-auto">
        <div className="max-w-7xl mx-auto px-4 py-4 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs text-gray-500">
          <span>ETH Sweeper — Ethereum Address Scanner</span>
          <div className="flex items-center gap-4">
            <span>
              Data by{' '}
              <a
                href="https://etherscan.io"
                target="_blank"
                rel="noopener noreferrer"
                className="text-gray-400 hover:text-white transition-colors"
              >
                Etherscan API
              </a>
            </span>
            <span className="text-gray-700">|</span>
            <span>Built with Go + React + Cytoscape.js</span>
          </div>
        </div>
      </footer>
    </div>
  );
}

export default App;
```

- [ ] **Step 3: Verify frontend compiles**

Run: `cd frontend && npx tsc --noEmit`
Expected: No type errors.

- [ ] **Step 4: Verify dev server runs**

Run: `cd frontend && npm run dev`
Expected: Compiles without errors. Page loads at http://localhost:5173 with login/register button visible.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/main.tsx frontend/src/App.tsx
git commit -m "feat: integrate auth into App with backend sync and localStorage fallback"
```

---

### Task 11: End-to-End Verification

- [ ] **Step 1: Start all services**

```bash
docker compose up mongo -d
cd backend && go run main.go &
cd frontend && npm run dev &
```

- [ ] **Step 2: Test unauthenticated flow**

1. Open http://localhost:5173
2. Verify "登入 / 註冊" button is visible
3. Scan an address — should work as before
4. Mark an address, set a name — saved to localStorage only

- [ ] **Step 3: Test register + login flow**

1. Click "登入 / 註冊"
2. Switch to "註冊" tab
3. Register with email + password
4. Verify modal closes, email shown in header
5. Mark an address, set a name
6. Refresh the page — marks/names should persist from backend

- [ ] **Step 4: Test logout and fallback**

1. Click "登出"
2. Verify "登入 / 註冊" button reappears
3. Marks/names still visible from localStorage
4. Login again — backend data loads

- [ ] **Step 5: Final commit**

```bash
git add -A
git commit -m "feat: complete Phase 1 - MongoDB, JWT auth, user data persistence"
```
