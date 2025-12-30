// Copyright 2025, Command Line Inc.
// SPDX-License-Identifier: Apache-2.0

package configsync

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/google/go-github/v60/github"
	"golang.org/x/oauth2"
)

// GitHubSync handles syncing config to/from GitHub
type GitHubSync struct {
	client *github.Client
	owner  string
	repo   string
	path   string
}

// NewGitHubSync creates a new GitHub sync instance
// repo format: "owner/repo" or "owner/repo:path/to/file.json"
func NewGitHubSync(token, repo string) (*GitHubSync, error) {
	if token == "" {
		return nil, fmt.Errorf("GitHub token is required")
	}
	if repo == "" {
		return nil, fmt.Errorf("GitHub repo is required")
	}

	// Parse repo and optional path
	parts := strings.SplitN(repo, ":", 2)
	repoPart := parts[0]
	path := "waveterm-config.json"
	if len(parts) > 1 {
		path = parts[1]
	}

	repoParts := strings.Split(repoPart, "/")
	if len(repoParts) != 2 {
		return nil, fmt.Errorf("invalid repo format, expected owner/repo")
	}

	owner := repoParts[0]
	repoName := repoParts[1]

	// Create GitHub client
	ctx := context.Background()
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: token},
	)
	tc := oauth2.NewClient(ctx, ts)
	client := github.NewClient(tc)

	return &GitHubSync{
		client: client,
		owner:  owner,
		repo:   repoName,
		path:   path,
	}, nil
}

// Upload uploads config data to GitHub
func (g *GitHubSync) Upload(ctx context.Context, data []byte) error {
	content := base64.StdEncoding.EncodeToString(data)
	message := "Sync Wave Terminal config - Automated sync"

	// Check if file exists
	file, _, _, err := g.client.Repositories.GetContents(ctx, g.owner, g.repo, g.path, nil)
	var sha *string
	if err == nil && file != nil {
		sha = file.SHA
	}

	opts := &github.RepositoryContentFileOptions{
		Message: github.String(message),
		Content: []byte(content),
		Branch:  github.String("main"),
	}
	if sha != nil {
		opts.SHA = sha
	}

	_, _, err = g.client.Repositories.CreateFile(ctx, g.owner, g.repo, g.path, opts)
	if err != nil {
		return fmt.Errorf("error uploading to GitHub: %w", err)
	}

	return nil
}

// Download downloads config data from GitHub
func (g *GitHubSync) Download(ctx context.Context) ([]byte, error) {
	file, _, _, err := g.client.Repositories.GetContents(ctx, g.owner, g.repo, g.path, nil)
	if err != nil {
		return nil, fmt.Errorf("error downloading from GitHub: %w", err)
	}

	if file.Content == nil {
		return nil, fmt.Errorf("file content is nil")
	}

	content, err := base64.StdEncoding.DecodeString(*file.Content)
	if err != nil {
		return nil, fmt.Errorf("error decoding file content: %w", err)
	}

	return content, nil
}

