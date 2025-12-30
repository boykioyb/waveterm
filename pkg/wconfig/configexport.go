// Copyright 2025, Command Line Inc.
// SPDX-License-Identifier: Apache-2.0

package wconfig

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/wavetermdev/waveterm/pkg/wavebase"
	"github.com/wavetermdev/waveterm/pkg/waveobj"
)

// ConfigExportData represents the exported configuration structure
type ConfigExportData struct {
	Version    string                 `json:"version"`
	ExportDate string                 `json:"exportDate"`
	ConfigFiles map[string]interface{} `json:"configFiles"`
}

// ConfigFileList defines which config files should be exported
var ConfigFileList = []string{
	SettingsFile,
	ConnectionsFile,
	"widgets.json",
	"waveai.json",
	"termthemes.json",
}

// ConfigDirList defines which config directories should be exported
var ConfigDirList = []string{
	"presets",
}

// ExportConfig exports all configuration files (except secrets) to a JSON structure
func ExportConfig() ([]byte, error) {
	configDir := wavebase.GetWaveConfigDir()
	exportData := ConfigExportData{
		Version:     "1.0",
		ExportDate:  time.Now().UTC().Format(time.RFC3339),
		ConfigFiles: make(map[string]interface{}),
	}

	// Export individual config files
	for _, fileName := range ConfigFileList {
		filePath := filepath.Join(configDir, fileName)
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			continue // Skip if file doesn't exist
		}

		configData, errs := ReadWaveHomeConfigFile(fileName)
		if len(errs) > 0 {
			// Log errors but continue
			for _, cerr := range errs {
				fmt.Printf("Warning: error reading %s: %s\n", fileName, cerr.Err)
			}
		}
		if configData != nil && len(configData) > 0 {
			exportData.ConfigFiles[fileName] = configData
		}
	}

	// Export config directories
	for _, dirName := range ConfigDirList {
		dirPath := filepath.Join(configDir, dirName)
		if _, err := os.Stat(dirPath); os.IsNotExist(err) {
			continue // Skip if directory doesn't exist
		}

		dirData := make(map[string]interface{})
		entries, err := os.ReadDir(dirPath)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			if filepath.Ext(entry.Name()) != ".json" {
				continue
			}

			filePath := filepath.Join(dirName, entry.Name())
			configData, errs := ReadWaveHomeConfigFile(filePath)
			if len(errs) > 0 {
				continue
			}
			if configData != nil && len(configData) > 0 {
				dirData[entry.Name()] = configData
			}
		}

		if len(dirData) > 0 {
			exportData.ConfigFiles[dirName] = dirData
		}
	}

	// Marshal to JSON
	jsonData, err := json.MarshalIndent(exportData, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("error marshaling export data: %w", err)
	}

	return jsonData, nil
}

// ImportConfig imports configuration from JSON data
func ImportConfig(data []byte, createBackup bool) error {
	var exportData ConfigExportData
	if err := json.Unmarshal(data, &exportData); err != nil {
		return fmt.Errorf("error unmarshaling import data: %w", err)
	}

	// Validate version
	if exportData.Version != "1.0" {
		return fmt.Errorf("unsupported export version: %s", exportData.Version)
	}

	configDir := wavebase.GetWaveConfigDir()

	// Create backup if requested
	if createBackup {
		backupDir := filepath.Join(configDir, "backups")
		if err := os.MkdirAll(backupDir, 0755); err != nil {
			return fmt.Errorf("error creating backup directory: %w", err)
		}

		backupFile := filepath.Join(backupDir, fmt.Sprintf("config-backup-%s.json", time.Now().Format("20060102-150405")))
		exportBackup, err := ExportConfig()
		if err == nil {
			if err := os.WriteFile(backupFile, exportBackup, 0644); err != nil {
				return fmt.Errorf("error creating backup: %w", err)
			}
		}
	}

	// Import config files
	for fileName, configData := range exportData.ConfigFiles {
		// Handle directory exports (like presets/)
		if dirData, ok := configData.(map[string]interface{}); ok {
			isDir := false
			for _, dirName := range ConfigDirList {
				if fileName == dirName {
					isDir = true
					break
				}
			}
			if isDir {
				for subFileName, subConfigData := range dirData {
					if subConfigMap, ok := subConfigData.(map[string]interface{}); ok {
						filePath := filepath.Join(fileName, subFileName)
						if err := WriteWaveHomeConfigFile(filePath, waveobj.MetaMapType(subConfigMap)); err != nil {
							return fmt.Errorf("error writing %s: %w", filePath, err)
						}
					}
				}
				continue
			}
		}

		// Handle regular config files
		if configMap, ok := configData.(map[string]interface{}); ok {
			// Skip secrets file
			if fileName == "secrets" {
				continue
			}

			// Ensure directory exists for nested paths
			fileDir := filepath.Dir(fileName)
			if fileDir != "." {
				fullDir := filepath.Join(configDir, fileDir)
				if err := os.MkdirAll(fullDir, 0755); err != nil {
					return fmt.Errorf("error creating directory %s: %w", fileDir, err)
				}
			}

			if err := WriteWaveHomeConfigFile(fileName, waveobj.MetaMapType(configMap)); err != nil {
				return fmt.Errorf("error writing %s: %w", fileName, err)
			}
		}
	}

	return nil
}

