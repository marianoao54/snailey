package auth

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

var (
	ErrInvalidToken = errors.New("invalid token")
)

type TokenService struct {
	privateKey *ecdsa.PrivateKey
}

const devKeyPath = "secrets/jwt_es256_private.pem"

// NewTokenService loads the ES256 private key. Priority:
//  1. JWT_PRIVATE_KEY_PATH env → read PEM file (production)
//  2. secrets/jwt_es256_private.pem exists → read it (dev persistence)
//  3. Generate new key → write to secrets/jwt_es256_private.pem (first dev run)
func NewTokenService() *TokenService {
	if path := os.Getenv("JWT_PRIVATE_KEY_PATH"); path != "" {
		key, err := loadKeyFromFile(path)
		if err != nil {
			log.Fatal().Err(err).Str("path", path).Msg("failed to load JWT private key from JWT_PRIVATE_KEY_PATH")
		}
		log.Info().Str("path", path).Msg("JWT private key loaded from file")
		return &TokenService{privateKey: key}
	}

	// Dev fallback: try to load persisted dev key
	if key, err := loadKeyFromFile(devKeyPath); err == nil {
		log.Info().Str("path", devKeyPath).Msg("JWT private key loaded from dev file (persistent across restarts)")
		return &TokenService{privateKey: key}
	}

	// First dev run: generate and persist
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to generate ECDSA key")
	}

	if err := saveKeyToFile(key, devKeyPath); err != nil {
		log.Warn().Err(err).Msg("generated ephemeral JWT key (could not persist to disk — tokens will NOT survive restart)")
	} else {
		log.Info().Str("path", devKeyPath).Msg("generated and persisted new JWT private key for dev")
	}

	return &TokenService{privateKey: key}
}

func loadKeyFromFile(path string) (*ecdsa.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read key file: %w", err)
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("no PEM block found in %s", path)
	}

	// Try PKCS8 first (openssl genpkey), then EC (openssl ecparam)
	if key, err := x509.ParseECPrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse key: %w", err)
	}
	key, ok := parsed.(*ecdsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("key is not ECDSA")
	}
	return key, nil
}

func saveKeyToFile(key *ecdsa.PrivateKey, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	der, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	return pem.Encode(f, &pem.Block{Type: "EC PRIVATE KEY", Bytes: der})
}

type CustomClaims struct {
	jwt.RegisteredClaims
	CustomerID *uuid.UUID `json:"customer_id,omitempty"`
	AdminID    *uuid.UUID `json:"admin_id,omitempty"`
	Role       string     `json:"role,omitempty"`
	IsNew      bool       `json:"is_new,omitempty"`
}

func (s *TokenService) GenerateCustomerToken(customerID uuid.UUID) (string, error) {
	claims := CustomClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   customerID.String(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
		CustomerID: &customerID,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	return token.SignedString(s.privateKey)
}

func (s *TokenService) GenerateAdminToken(adminID uuid.UUID, role string) (string, error) {
	claims := CustomClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   adminID.String(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(8 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
		AdminID: &adminID,
		Role:    role,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	return token.SignedString(s.privateKey)
}

func (s *TokenService) GenerateRegistrationToken(phone string) (string, error) {
	claims := CustomClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   phone,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
		IsNew: true,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	return token.SignedString(s.privateKey)
}

func (s *TokenService) GenerateRefreshToken() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// HashRefreshToken returns the SHA-256 hex digest of a plaintext refresh token.
// SHA-256 is sufficient (no key stretching needed) because refresh tokens are
// 256-bit random values — brute force is computationally infeasible.
func HashRefreshToken(plaintext string) string {
	h := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(h[:])
}

func (s *TokenService) VerifyToken(tokenString string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodECDSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return &s.privateKey.PublicKey, nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, ErrInvalidToken
}

func (s *TokenService) GenerateQRToken(customerID uuid.UUID) (string, error) {
	claims := CustomClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   customerID.String(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * time.Second)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
		CustomerID: &customerID,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	return token.SignedString(s.privateKey)
}

func (s *TokenService) ValidateQRToken(tokenString string) (*CustomClaims, error) {
	return s.VerifyToken(tokenString) // VerifyToken already does all the checks including ExpiresAt
}

func (s *TokenService) JWKS() map[string]interface{} {
	pubKey := s.privateKey.PublicKey
	return map[string]interface{}{
		"keys": []map[string]interface{}{
			{
				"kty": "EC",
				"crv": "P-256",
				"use": "sig",
				"alg": "ES256",
				"kid": "dev-key-1",
				"x":   base64.RawURLEncoding.EncodeToString(pubKey.X.Bytes()),
				"y":   base64.RawURLEncoding.EncodeToString(pubKey.Y.Bytes()),
			},
		},
	}
}
