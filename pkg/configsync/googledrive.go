// Copyright 2025, Command Line Inc.
// SPDX-License-Identifier: Apache-2.0

package configsync

import (
	"bytes"
	"context"
	"fmt"
	"io"

	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
	"golang.org/x/oauth2"
)

// GoogleDriveSync handles syncing config to/from Google Drive
type GoogleDriveSync struct {
	service *drive.Service
	fileId  string
}

// NewGoogleDriveSync creates a new Google Drive sync instance
func NewGoogleDriveSync(token, fileId string) (*GoogleDriveSync, error) {
	if token == "" {
		return nil, fmt.Errorf("Google Drive token is required")
	}
	if fileId == "" {
		return nil, fmt.Errorf("Google Drive file ID is required")
	}

	ctx := context.Background()
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: token},
	)
	service, err := drive.NewService(ctx, option.WithTokenSource(ts))
	if err != nil {
		return nil, fmt.Errorf("error creating Google Drive service: %w", err)
	}

	return &GoogleDriveSync{
		service: service,
		fileId:  fileId,
	}, nil
}

// Upload uploads config data to Google Drive
func (g *GoogleDriveSync) Upload(ctx context.Context, data []byte) error {
	file := &drive.File{
		Name: "waveterm-config.json",
	}
	
	_, err := g.service.Files.Update(g.fileId, file).
		Media(bytes.NewReader(data)).
		Context(ctx).
		Do()
	if err != nil {
		return fmt.Errorf("error uploading to Google Drive: %w", err)
	}

	return nil
}

// Download downloads config data from Google Drive
func (g *GoogleDriveSync) Download(ctx context.Context) ([]byte, error) {
	resp, err := g.service.Files.Get(g.fileId).
		Context(ctx).
		Download()
	if err != nil {
		return nil, fmt.Errorf("error downloading from Google Drive: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %w", err)
	}

	return data, nil
}

