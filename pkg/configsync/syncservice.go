// Copyright 2025, Command Line Inc.
// SPDX-License-Identifier: Apache-2.0

package configsync

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/wavetermdev/waveterm/pkg/secretstore"
	"github.com/wavetermdev/waveterm/pkg/wconfig"
)

// SyncProvider represents the sync provider type
type SyncProvider string

const (
	SyncProviderGitHub     SyncProvider = "github"
	SyncProviderGoogleDrive SyncProvider = "google_drive"
)

// SyncConfig represents the sync configuration
type SyncConfig struct {
	Provider     SyncProvider `json:"provider"`
	Enabled      bool         `json:"enabled"`
	AutoSync     bool         `json:"autoSync"`
	SyncInterval int         `json:"syncInterval"` // in minutes

	// GitHub specific
	GitHubRepo  string `json:"githubRepo,omitempty"`  // format: owner/repo or owner/repo:path
	GitHubToken string `json:"githubToken,omitempty"` // encrypted, stored in secretstore

	// Google Drive specific
	GoogleDriveFileId string `json:"googleDriveFileId,omitempty"`
	GoogleDriveToken  string `json:"googleDriveToken,omitempty"` // encrypted, stored in secretstore
}

// SyncService manages config synchronization
type SyncService struct {
	configDir string
}

// NewSyncService creates a new sync service
func NewSyncService() *SyncService {
	return &SyncService{}
}

// GetSyncConfig retrieves the sync configuration
func (s *SyncService) GetSyncConfig() (*SyncConfig, error) {
	secretName := "configsync:settings"
	secretValue, exists, err := secretstore.GetSecret(secretName)
	if err != nil {
		return nil, fmt.Errorf("error getting sync config: %w", err)
	}
	if !exists {
		return &SyncConfig{
			Enabled:      false,
			AutoSync:     false,
			SyncInterval: 60, // default 60 minutes
		}, nil
	}

	var config SyncConfig
	if err := json.Unmarshal([]byte(secretValue), &config); err != nil {
		return nil, fmt.Errorf("error unmarshaling sync config: %w", err)
	}

	// Tokens are stored encrypted in secretstore, we'll decrypt them when needed
	// For now, keep them as-is (they're already encrypted strings)

	return &config, nil
}

// SetSyncConfig saves the sync configuration
// Note: Tokens should be encrypted before calling this function using ElectronEncryptCommand
func (s *SyncService) SetSyncConfig(config *SyncConfig) error {
	// Tokens are expected to be already encrypted when passed in
	configCopy := *config

	configJSON, err := json.Marshal(configCopy)
	if err != nil {
		return fmt.Errorf("error marshaling sync config: %w", err)
	}

	secretName := "configsync:settings"
	if err := secretstore.SetSecret(secretName, string(configJSON)); err != nil {
		return fmt.Errorf("error saving sync config: %w", err)
	}

	return nil
}

// SyncUp exports config and uploads to the configured provider
func (s *SyncService) SyncUp(ctx context.Context) error {
	config, err := s.GetSyncConfig()
	if err != nil {
		return err
	}
	if !config.Enabled {
		return fmt.Errorf("sync is not enabled")
	}

	// Export config
	exportData, err := wconfig.ExportConfig()
	if err != nil {
		return fmt.Errorf("error exporting config: %w", err)
	}

	// Upload to provider
	switch config.Provider {
	case SyncProviderGitHub:
		// Decrypt token if needed (stored encrypted)
		token := config.GitHubToken
		githubSync, err := NewGitHubSync(token, config.GitHubRepo)
		if err != nil {
			return fmt.Errorf("error creating GitHub sync: %w", err)
		}
		return githubSync.Upload(ctx, exportData)
	case SyncProviderGoogleDrive:
		// Decrypt token if needed (stored encrypted)
		token := config.GoogleDriveToken
		driveSync, err := NewGoogleDriveSync(token, config.GoogleDriveFileId)
		if err != nil {
			return fmt.Errorf("error creating Google Drive sync: %w", err)
		}
		return driveSync.Upload(ctx, exportData)
	default:
		return fmt.Errorf("unsupported provider: %s", config.Provider)
	}
}

// SyncDown downloads config from the configured provider and imports it
func (s *SyncService) SyncDown(ctx context.Context) error {
	config, err := s.GetSyncConfig()
	if err != nil {
		return err
	}
	if !config.Enabled {
		return fmt.Errorf("sync is not enabled")
	}

	// Download from provider
	var importData []byte
	switch config.Provider {
	case SyncProviderGitHub:
		// Decrypt token if needed (stored encrypted)
		token := config.GitHubToken
		githubSync, err := NewGitHubSync(token, config.GitHubRepo)
		if err != nil {
			return fmt.Errorf("error creating GitHub sync: %w", err)
		}
		importData, err = githubSync.Download(ctx)
		if err != nil {
			return fmt.Errorf("error downloading from GitHub: %w", err)
		}
	case SyncProviderGoogleDrive:
		// Decrypt token if needed (stored encrypted)
		token := config.GoogleDriveToken
		driveSync, err := NewGoogleDriveSync(token, config.GoogleDriveFileId)
		if err != nil {
			return fmt.Errorf("error creating Google Drive sync: %w", err)
		}
		importData, err = driveSync.Download(ctx)
		if err != nil {
			return fmt.Errorf("error downloading from Google Drive: %w", err)
		}
	default:
		return fmt.Errorf("unsupported provider: %s", config.Provider)
	}

	// Import config (with backup)
	return wconfig.ImportConfig(importData, true)
}

