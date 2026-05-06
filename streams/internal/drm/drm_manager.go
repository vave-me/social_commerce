package drm

import (
	"context"

	"crypto/rand"

	"encoding/base64"

	"fmt"
	"io"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

// DRMProvider represents different DRM systems
type DRMProvider string

const (
	DRMProviderWidevine  DRMProvider = "widevine"
	DRMProviderFairPlay  DRMProvider = "fairplay"
	DRMProviderPlayReady DRMProvider = "playready"
	DRMProviderClearKey  DRMProvider = "clearkey"
)

// DRMManager handles Digital Rights Management for streams
type DRMManager struct {
	providers map[DRMProvider]DRMProviderInterface
	keys      sync.Map // map[string]*ContentKey
	licenses  sync.Map // map[string]*License
	logger    zerolog.Logger
	config    *DRMConfig
}

// DRMConfig contains DRM configuration
type DRMConfig struct {
	// Provider configurations
	WidevineConfig  *WidevineConfig
	FairPlayConfig  *FairPlayConfig
	PlayReadyConfig *PlayReadyConfig

	// General settings
	DefaultProvider       DRMProvider
	KeyRotationInterval   time.Duration
	LicenseDuration       time.Duration
	MaxDevicesPerUser     int
	EnableOfflinePlayback bool
	EnableHDCP            bool
	MinHDCPVersion        string
}

// WidevineConfig contains Google Widevine configuration
type WidevineConfig struct {
	LicenseServerURL string
	SigningKey       []byte
	SigningIV        []byte
	ProviderName     string
	ContentID        string
}

// FairPlayConfig contains Apple FairPlay configuration
type FairPlayConfig struct {
	CertificateURL   string
	LicenseServerURL string
	PrivateKey       []byte
	ASK              []byte // Application Secret Key
}

// PlayReadyConfig contains Microsoft PlayReady configuration
type PlayReadyConfig struct {
	LicenseServerURL string
	ServiceID        string
	PrivateKey       []byte
}

// ContentKey represents an encryption key for content
type ContentKey struct {
	KeyID      string
	Key        []byte
	IV         []byte
	Provider   DRMProvider
	StreamID   string
	CreatedAt  time.Time
	ExpiresAt  time.Time
	IsRotating bool
}

// License represents a DRM license
type License struct {
	LicenseID    string
	UserID       string
	DeviceID     string
	StreamID     string
	Provider     DRMProvider
	IssuedAt     time.Time
	ExpiresAt    time.Time
	Restrictions *LicenseRestrictions
	Revoked      bool
}

// LicenseRestrictions defines playback restrictions
type LicenseRestrictions struct {
	MaxResolution      string // e.g., "1080p", "4K"
	HDCPRequired       bool
	HDCPVersion        string   // e.g., "2.2"
	AllowedOutputs     []string // e.g., ["hdmi", "internal"]
	PlaybackDuration   time.Duration
	RentalDuration     time.Duration
	OfflinePlayback    bool
	MaxPlaybackDevices int
}

// DRMProviderInterface defines the interface for DRM providers
type DRMProviderInterface interface {
	GenerateContentKey(ctx context.Context, streamID string) (*ContentKey, error)
	IssueLicense(ctx context.Context, request *LicenseRequest) (*License, error)
	RevokeLicense(ctx context.Context, licenseID string) error
	GetLicenseStatus(ctx context.Context, licenseID string) (*LicenseStatus, error)
}

// LicenseRequest represents a license request from a client
type LicenseRequest struct {
	UserID      string
	DeviceID    string
	StreamID    string
	Provider    DRMProvider
	Challenge   []byte // Provider-specific challenge data
	DeviceInfo  *DeviceInfo
	RequestTime time.Time
}

// DeviceInfo contains information about the requesting device
type DeviceInfo struct {
	DeviceType  string // "mobile", "desktop", "tv", "tablet"
	OS          string
	OSVersion   string
	Browser     string
	AppVersion  string
	HDCPVersion string
	DisplayInfo *DisplayInfo
}

// DisplayInfo contains display capabilities
type DisplayInfo struct {
	Width        int
	Height       int
	HDRSupported bool
	MaxFPS       int
}

// LicenseStatus represents the status of a license
type LicenseStatus struct {
	Valid        bool
	Revoked      bool
	Expired      bool
	TimeLeft     time.Duration
	Restrictions *LicenseRestrictions
}

// NewDRMManager creates a new DRM manager
func NewDRMManager(config *DRMConfig, logger zerolog.Logger) *DRMManager {
	fmt.Printf("[STREAMS-DRM] Initializing DRM manager with provider: %s\n", config.DefaultProvider)
	dm := &DRMManager{
		providers: make(map[DRMProvider]DRMProviderInterface),
		logger:    logger,
		config:    config,
	}

	// Initialize providers based on configuration
	if config.WidevineConfig != nil {
		dm.providers[DRMProviderWidevine] = NewWidevineProvider(config.WidevineConfig, logger)
	}
	if config.FairPlayConfig != nil {
		dm.providers[DRMProviderFairPlay] = NewFairPlayProvider(config.FairPlayConfig, logger)
	}
	if config.PlayReadyConfig != nil {
		dm.providers[DRMProviderPlayReady] = NewPlayReadyProvider(config.PlayReadyConfig, logger)
	}

	// Always include ClearKey for testing
	dm.providers[DRMProviderClearKey] = NewClearKeyProvider(logger)

	return dm
}

// GenerateContentKeys generates encryption keys for a stream
func (dm *DRMManager) GenerateContentKeys(ctx context.Context, streamID string, providers []DRMProvider) (map[DRMProvider]*ContentKey, error) {
	fmt.Printf("[STREAMS-DRM] Generating content keys for stream %s, providers: %v\n", streamID, providers)
	keys := make(map[DRMProvider]*ContentKey)

	for _, provider := range providers {
		if providerImpl, ok := dm.providers[provider]; ok {
			key, err := providerImpl.GenerateContentKey(ctx, streamID)
			if err != nil {
				dm.logger.Error().Err(err).Str("provider", string(provider)).Msg("Failed to generate content key")
				continue
			}

			// Store key
			dm.keys.Store(key.KeyID, key)
			keys[provider] = key

			dm.logger.Info().
				Str("stream_id", streamID).
				Str("provider", string(provider)).
				Str("key_id", key.KeyID).
				Msg("Generated content key")
		}
	}

	if len(keys) == 0 {
		return nil, fmt.Errorf("failed to generate any content keys")
	}

	return keys, nil
}

// ProcessLicenseRequest processes a DRM license request
func (dm *DRMManager) ProcessLicenseRequest(ctx context.Context, request *LicenseRequest) (*License, []byte, error) {
	// Validate request
	if err := dm.validateLicenseRequest(request); err != nil {
		return nil, nil, fmt.Errorf("invalid license request: %w", err)
	}

	// Get provider
	provider, ok := dm.providers[request.Provider]
	if !ok {
		return nil, nil, fmt.Errorf("unsupported DRM provider: %s", request.Provider)
	}

	// Check if user has reached device limit
	if err := dm.checkDeviceLimit(request.UserID, request.DeviceID); err != nil {
		return nil, nil, err
	}

	// Issue license
	license, err := provider.IssueLicense(ctx, request)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to issue license: %w", err)
	}

	// Store license
	dm.licenses.Store(license.LicenseID, license)

	// Generate license response based on provider
	response, err := dm.generateLicenseResponse(license, request.Provider)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate license response: %w", err)
	}

	dm.logger.Info().
		Str("license_id", license.LicenseID).
		Str("user_id", request.UserID).
		Str("stream_id", request.StreamID).
		Str("provider", string(request.Provider)).
		Msg("Issued DRM license")

	return license, response, nil
}

// RevokeLicense revokes a DRM license
func (dm *DRMManager) RevokeLicense(ctx context.Context, licenseID string) error {
	// Get license
	licenseInterface, ok := dm.licenses.Load(licenseID)
	if !ok {
		return fmt.Errorf("license not found: %s", licenseID)
	}

	license := licenseInterface.(*License)

	// Get provider
	provider, ok := dm.providers[license.Provider]
	if !ok {
		return fmt.Errorf("provider not found: %s", license.Provider)
	}

	// Revoke license
	if err := provider.RevokeLicense(ctx, licenseID); err != nil {
		return fmt.Errorf("failed to revoke license: %w", err)
	}

	// Mark as revoked
	license.Revoked = true
	dm.licenses.Store(licenseID, license)

	dm.logger.Info().
		Str("license_id", licenseID).
		Str("user_id", license.UserID).
		Msg("Revoked DRM license")

	return nil
}

// GetContentKey retrieves a content key by ID
func (dm *DRMManager) GetContentKey(keyID string) (*ContentKey, error) {
	keyInterface, ok := dm.keys.Load(keyID)
	if !ok {
		return nil, fmt.Errorf("content key not found: %s", keyID)
	}

	return keyInterface.(*ContentKey), nil
}

// RotateKeys rotates encryption keys for a stream
func (dm *DRMManager) RotateKeys(ctx context.Context, streamID string) error {
	dm.logger.Info().Str("stream_id", streamID).Msg("Rotating content keys")

	// Find current keys for stream
	var currentKeys []*ContentKey
	dm.keys.Range(func(key, value interface{}) bool {
		contentKey := value.(*ContentKey)
		if contentKey.StreamID == streamID && !contentKey.IsRotating {
			currentKeys = append(currentKeys, contentKey)
		}
		return true
	})

	// Generate new keys for each provider
	for _, oldKey := range currentKeys {
		provider, ok := dm.providers[oldKey.Provider]
		if !ok {
			continue
		}

		// Mark old key as rotating
		oldKey.IsRotating = true
		oldKey.ExpiresAt = time.Now().Add(5 * time.Minute) // Grace period
		dm.keys.Store(oldKey.KeyID, oldKey)

		// Generate new key
		newKey, err := provider.GenerateContentKey(ctx, streamID)
		if err != nil {
			dm.logger.Error().Err(err).Str("provider", string(oldKey.Provider)).Msg("Failed to rotate key")
			continue
		}

		dm.keys.Store(newKey.KeyID, newKey)

		dm.logger.Info().
			Str("old_key_id", oldKey.KeyID).
			Str("new_key_id", newKey.KeyID).
			Str("provider", string(oldKey.Provider)).
			Msg("Rotated content key")
	}

	return nil
}

// validateLicenseRequest validates a license request
func (dm *DRMManager) validateLicenseRequest(request *LicenseRequest) error {
	if request.UserID == "" {
		return fmt.Errorf("user ID is required")
	}
	if request.DeviceID == "" {
		return fmt.Errorf("device ID is required")
	}
	if request.StreamID == "" {
		return fmt.Errorf("stream ID is required")
	}
	if request.Provider == "" {
		return fmt.Errorf("DRM provider is required")
	}

	return nil
}

// checkDeviceLimit checks if user has reached device limit
func (dm *DRMManager) checkDeviceLimit(userID, deviceID string) error {
	if dm.config.MaxDevicesPerUser <= 0 {
		return nil // No limit
	}

	// Count active licenses for user
	deviceCount := 0
	devices := make(map[string]bool)

	dm.licenses.Range(func(key, value interface{}) bool {
		license := value.(*License)
		if license.UserID == userID && !license.Revoked && license.ExpiresAt.After(time.Now()) {
			devices[license.DeviceID] = true
		}
		return true
	})

	deviceCount = len(devices)

	// Check if adding new device would exceed limit
	if _, exists := devices[deviceID]; !exists {
		deviceCount++
	}

	if deviceCount > dm.config.MaxDevicesPerUser {
		return fmt.Errorf("device limit exceeded: max %d devices allowed", dm.config.MaxDevicesPerUser)
	}

	return nil
}

// generateLicenseResponse generates provider-specific license response
func (dm *DRMManager) generateLicenseResponse(license *License, provider DRMProvider) ([]byte, error) {
	// This would contain provider-specific license packaging
	// For now, return a simple JSON response
	response := map[string]interface{}{
		"license_id": license.LicenseID,
		"expires_at": license.ExpiresAt.Unix(),
		"provider":   string(provider),
	}

	// Add provider-specific data
	switch provider {
	case DRMProviderClearKey:
		// For ClearKey, include the actual key
		if keyInterface, ok := dm.keys.Load(license.StreamID); ok {
			key := keyInterface.(*ContentKey)
			response["key"] = base64.StdEncoding.EncodeToString(key.Key)
			response["key_id"] = key.KeyID
		}
	}

	// In production, this would be properly encrypted/signed
	return []byte(fmt.Sprintf("%v", response)), nil
}

// CleanupExpiredLicenses removes expired licenses
func (dm *DRMManager) CleanupExpiredLicenses() {
	now := time.Now()
	var toDelete []string

	dm.licenses.Range(func(key, value interface{}) bool {
		license := value.(*License)
		if license.ExpiresAt.Before(now) {
			toDelete = append(toDelete, key.(string))
		}
		return true
	})

	for _, licenseID := range toDelete {
		dm.licenses.Delete(licenseID)
	}

	if len(toDelete) > 0 {
		dm.logger.Info().Int("count", len(toDelete)).Msg("Cleaned up expired licenses")
	}
}

// GetStreamProtectionInfo returns DRM protection info for HLS manifest
func (dm *DRMManager) GetStreamProtectionInfo(streamID string) *StreamProtectionInfo {
	info := &StreamProtectionInfo{
		StreamID: streamID,
		Systems:  make(map[DRMProvider]*SystemProtectionInfo),
	}

	// Find all keys for this stream
	dm.keys.Range(func(key, value interface{}) bool {
		contentKey := value.(*ContentKey)
		if contentKey.StreamID == streamID && !contentKey.IsRotating {
			info.Systems[contentKey.Provider] = &SystemProtectionInfo{
				KeyID:      contentKey.KeyID,
				SystemID:   getSystemID(contentKey.Provider),
				LicenseURL: dm.getLicenseURL(contentKey.Provider),
			}
		}
		return true
	})

	return info
}

// StreamProtectionInfo contains DRM info for a stream
type StreamProtectionInfo struct {
	StreamID string
	Systems  map[DRMProvider]*SystemProtectionInfo
}

// SystemProtectionInfo contains DRM system specific info
type SystemProtectionInfo struct {
	KeyID      string
	SystemID   string
	LicenseURL string
	PSSH       []byte // Protection System Specific Header
}

// getSystemID returns the system ID for a DRM provider
func getSystemID(provider DRMProvider) string {
	switch provider {
	case DRMProviderWidevine:
		return "edef8ba9-79d6-4ace-a3c8-27dcd51d21ed"
	case DRMProviderPlayReady:
		return "9a04f079-9840-4286-ab92-e65be0885f95"
	case DRMProviderFairPlay:
		return "94ce86fb-07ff-4f43-adb8-93d2fa968ca2"
	case DRMProviderClearKey:
		return "1077efec-c0b2-4d02-ace3-3c1e52e2fb4b"
	default:
		return ""
	}
}

// getLicenseURL returns the license server URL for a provider
func (dm *DRMManager) getLicenseURL(provider DRMProvider) string {
	switch provider {
	case DRMProviderWidevine:
		if dm.config.WidevineConfig != nil {
			return dm.config.WidevineConfig.LicenseServerURL
		}
	case DRMProviderFairPlay:
		if dm.config.FairPlayConfig != nil {
			return dm.config.FairPlayConfig.LicenseServerURL
		}
	case DRMProviderPlayReady:
		if dm.config.PlayReadyConfig != nil {
			return dm.config.PlayReadyConfig.LicenseServerURL
		}
	}
	return ""
}

// ClearKeyProvider implements DRM using ClearKey (for testing)
type ClearKeyProvider struct {
	logger zerolog.Logger
}

// NewClearKeyProvider creates a new ClearKey provider
func NewClearKeyProvider(logger zerolog.Logger) *ClearKeyProvider {
	return &ClearKeyProvider{logger: logger}
}

// GenerateContentKey generates a ClearKey content key
func (cp *ClearKeyProvider) GenerateContentKey(ctx context.Context, streamID string) (*ContentKey, error) {
	fmt.Printf("[STREAMS-DRM] ClearKey generating key for stream %s\n", streamID)
	// Generate random key and IV
	key := make([]byte, 16) // 128-bit key
	iv := make([]byte, 16)  // 128-bit IV

	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, err
	}

	keyID := uuid.New().String()

	return &ContentKey{
		KeyID:      keyID,
		Key:        key,
		IV:         iv,
		Provider:   DRMProviderClearKey,
		StreamID:   streamID,
		CreatedAt:  time.Now(),
		ExpiresAt:  time.Now().Add(24 * time.Hour),
		IsRotating: false,
	}, nil
}

// IssueLicense issues a ClearKey license
func (cp *ClearKeyProvider) IssueLicense(ctx context.Context, request *LicenseRequest) (*License, error) {
	return &License{
		LicenseID: uuid.New().String(),
		UserID:    request.UserID,
		DeviceID:  request.DeviceID,
		StreamID:  request.StreamID,
		Provider:  DRMProviderClearKey,
		IssuedAt:  time.Now(),
		ExpiresAt: time.Now().Add(24 * time.Hour),
		Revoked:   false,
	}, nil
}

// RevokeLicense revokes a ClearKey license
func (cp *ClearKeyProvider) RevokeLicense(ctx context.Context, licenseID string) error {
	// ClearKey doesn't have real revocation
	return nil
}

// GetLicenseStatus gets ClearKey license status
func (cp *ClearKeyProvider) GetLicenseStatus(ctx context.Context, licenseID string) (*LicenseStatus, error) {
	return &LicenseStatus{
		Valid:    true,
		Revoked:  false,
		Expired:  false,
		TimeLeft: 24 * time.Hour,
	}, nil
}

// Placeholder providers for Widevine, FairPlay, and PlayReady
// In production, these would integrate with actual DRM services

func NewWidevineProvider(config *WidevineConfig, logger zerolog.Logger) DRMProviderInterface {
	// Placeholder - would integrate with Widevine License Server
	return &ClearKeyProvider{logger: logger}
}

func NewFairPlayProvider(config *FairPlayConfig, logger zerolog.Logger) DRMProviderInterface {
	// Placeholder - would integrate with FairPlay Streaming
	return &ClearKeyProvider{logger: logger}
}

func NewPlayReadyProvider(config *PlayReadyConfig, logger zerolog.Logger) DRMProviderInterface {
	// Placeholder - would integrate with PlayReady License Server
	return &ClearKeyProvider{logger: logger}
}
