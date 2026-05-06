package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/rs/zerolog"
)

var (
	ErrInvalidStreamKey = errors.New("invalid stream key")
	ErrStreamKeyExpired = errors.New("stream key expired")
	ErrUnauthorized     = errors.New("unauthorized")
	ErrInvalidToken     = errors.New("invalid token")
)

// StreamAuthenticator handles authentication for streaming operations
type StreamAuthenticator struct {
	jwtSecret    []byte
	logger       zerolog.Logger
	streamKeys   map[string]*StreamKeyInfo // In production, use persistent storage
	tokenTTL     time.Duration
	streamKeyTTL time.Duration
}

// StreamKeyInfo contains information about a stream key
type StreamKeyInfo struct {
	StreamID  string
	UserID    string
	Key       string
	CreatedAt time.Time
	ExpiresAt time.Time
	IsActive  bool
	Protocol  string // RTMP, SRT, WebRTC
}

// StreamClaims represents JWT claims for stream access
type StreamClaims struct {
	StreamID string `json:"stream_id"`
	UserID   string `json:"user_id"`
	Role     string `json:"role"` // viewer, broadcaster, admin
	jwt.RegisteredClaims
}

// NewStreamAuthenticator creates a new stream authenticator
func NewStreamAuthenticator(jwtSecret string, logger zerolog.Logger) *StreamAuthenticator {
	return &StreamAuthenticator{
		jwtSecret:    []byte(jwtSecret),
		logger:       logger,
		streamKeys:   make(map[string]*StreamKeyInfo),
		tokenTTL:     24 * time.Hour,
		streamKeyTTL: 7 * 24 * time.Hour,
	}
}

// GenerateStreamKey generates a new stream key for broadcasting
func (sa *StreamAuthenticator) GenerateStreamKey(ctx context.Context, streamID, userID string) (*StreamKeyInfo, error) {
	// Generate random stream key
	key, err := generateSecureKey(32)
	if err != nil {
		return nil, fmt.Errorf("failed to generate stream key: %w", err)
	}
	
	keyInfo := &StreamKeyInfo{
		StreamID:  streamID,
		UserID:    userID,
		Key:       key,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(sa.streamKeyTTL),
		IsActive:  true,
	}
	
	// Store stream key (in production, persist to database)
	sa.streamKeys[key] = keyInfo
	
	sa.logger.Info().
		Str("stream_id", streamID).
		Str("user_id", userID).
		Time("expires_at", keyInfo.ExpiresAt).
		Msg("Stream key generated")
	
	return keyInfo, nil
}

// ValidateStreamKey validates a stream key for ingest
func (sa *StreamAuthenticator) ValidateStreamKey(ctx context.Context, streamKey string) (*StreamKeyInfo, error) {
	keyInfo, exists := sa.streamKeys[streamKey]
	if !exists {
		sa.logger.Warn().
			Str("stream_key", maskStreamKey(streamKey)).
			Msg("Stream key not found")
		return nil, ErrInvalidStreamKey
	}
	
	// Check if key is active
	if !keyInfo.IsActive {
		sa.logger.Warn().
			Str("stream_id", keyInfo.StreamID).
			Msg("Stream key is inactive")
		return nil, ErrInvalidStreamKey
	}
	
	// Check expiration
	if time.Now().After(keyInfo.ExpiresAt) {
		sa.logger.Warn().
			Str("stream_id", keyInfo.StreamID).
			Time("expired_at", keyInfo.ExpiresAt).
			Msg("Stream key expired")
		return nil, ErrStreamKeyExpired
	}
	
	sa.logger.Debug().
		Str("stream_id", keyInfo.StreamID).
		Str("user_id", keyInfo.UserID).
		Msg("Stream key validated")
	
	return keyInfo, nil
}

// RevokeStreamKey revokes a stream key
func (sa *StreamAuthenticator) RevokeStreamKey(ctx context.Context, streamKey string) error {
	keyInfo, exists := sa.streamKeys[streamKey]
	if !exists {
		return ErrInvalidStreamKey
	}
	
	keyInfo.IsActive = false
	
	sa.logger.Info().
		Str("stream_id", keyInfo.StreamID).
		Str("user_id", keyInfo.UserID).
		Msg("Stream key revoked")
	
	return nil
}

// GenerateViewerToken generates a JWT token for stream viewing
func (sa *StreamAuthenticator) GenerateViewerToken(ctx context.Context, streamID, userID string) (string, error) {
	claims := &StreamClaims{
		StreamID: streamID,
		UserID:   userID,
		Role:     "viewer",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(sa.tokenTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "streams-service",
			Subject:   userID,
			ID:        generateTokenID(),
		},
	}
	
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(sa.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}
	
	sa.logger.Debug().
		Str("stream_id", streamID).
		Str("user_id", userID).
		Msg("Viewer token generated")
	
	return tokenString, nil
}

// GenerateBroadcasterToken generates a JWT token for stream broadcasting
func (sa *StreamAuthenticator) GenerateBroadcasterToken(ctx context.Context, streamID, userID string) (string, error) {
	claims := &StreamClaims{
		StreamID: streamID,
		UserID:   userID,
		Role:     "broadcaster",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(sa.tokenTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "streams-service",
			Subject:   userID,
			ID:        generateTokenID(),
		},
	}
	
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(sa.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}
	
	sa.logger.Debug().
		Str("stream_id", streamID).
		Str("user_id", userID).
		Msg("Broadcaster token generated")
	
	return tokenString, nil
}

// ValidateToken validates a JWT token
func (sa *StreamAuthenticator) ValidateToken(ctx context.Context, tokenString string) (*StreamClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &StreamClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return sa.jwtSecret, nil
	})
	
	if err != nil {
		sa.logger.Warn().
			Err(err).
			Msg("Failed to parse token")
		return nil, ErrInvalidToken
	}
	
	claims, ok := token.Claims.(*StreamClaims)
	if !ok || !token.Valid {
		sa.logger.Warn().
			Bool("valid", token.Valid).
			Msg("Invalid token claims")
		return nil, ErrInvalidToken
	}
	
	sa.logger.Debug().
		Str("stream_id", claims.StreamID).
		Str("user_id", claims.UserID).
		Str("role", claims.Role).
		Msg("Token validated")
	
	return claims, nil
}

// CanViewStream checks if a user can view a stream
func (sa *StreamAuthenticator) CanViewStream(ctx context.Context, claims *StreamClaims, streamID string) bool {
	// Admin can view any stream
	if claims.Role == "admin" {
		return true
	}
	
	// Broadcaster can view their own stream
	if claims.Role == "broadcaster" && claims.StreamID == streamID {
		return true
	}
	
	// Viewer must have token for specific stream
	if claims.Role == "viewer" && claims.StreamID == streamID {
		return true
	}
	
	sa.logger.Warn().
		Str("user_id", claims.UserID).
		Str("role", claims.Role).
		Str("token_stream_id", claims.StreamID).
		Str("requested_stream_id", streamID).
		Msg("Access denied to stream")
	
	return false
}

// CanBroadcastStream checks if a user can broadcast to a stream
func (sa *StreamAuthenticator) CanBroadcastStream(ctx context.Context, claims *StreamClaims, streamID string) bool {
	// Only broadcaster or admin can broadcast
	if claims.Role != "broadcaster" && claims.Role != "admin" {
		return false
	}
	
	// Broadcaster must have token for specific stream
	if claims.Role == "broadcaster" && claims.StreamID != streamID {
		return false
	}
	
	return true
}

// ValidateIngestCredentials validates credentials for ingest protocols (RTMP/SRT)
func (sa *StreamAuthenticator) ValidateIngestCredentials(ctx context.Context, username, password string) (*StreamKeyInfo, error) {
	// For RTMP/SRT, we use stream key as password
	return sa.ValidateStreamKey(ctx, password)
}

// Helper functions

func generateSecureKey(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes)[:length], nil
}

func generateTokenID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return base64.URLEncoding.EncodeToString(bytes)
}

func maskStreamKey(key string) string {
	if len(key) <= 8 {
		return "****"
	}
	return key[:4] + "****" + key[len(key)-4:]
}

// ConstantTimeCompare performs constant-time comparison of two strings
func ConstantTimeCompare(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}