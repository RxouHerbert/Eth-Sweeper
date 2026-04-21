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
