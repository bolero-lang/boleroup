// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package release finds and downloads Bolero releases published on GitHub.
package release

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// DefaultAPI is the GitHub REST API.
const DefaultAPI = "https://api.github.com"

// ErrNoRelease reports a repository without published releases.
var ErrNoRelease = errors.New("no release published yet")

// Release is a published GitHub release.
type Release struct {
	Tag        string    `json:"tag_name"`
	Name       string    `json:"name"`
	Published  time.Time `json:"published_at"`
	Draft      bool      `json:"draft"`
	Prerelease bool      `json:"prerelease"`
	Assets     []Asset   `json:"assets"`
}

// Asset is a file attached to a release.
type Asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
	Size int64  `json:"size"`
}

// Asset returns the asset with the given name.
func (r *Release) Asset(name string) (Asset, bool) {
	return r.FindAsset(func(n string) bool { return n == name })
}

// FindAsset returns the first asset whose name matches.
func (r *Release) FindAsset(match func(name string) bool) (Asset, bool) {
	for _, a := range r.Assets {
		if match(a.Name) {
			return a, true
		}
	}
	return Asset{}, false
}

// Client talks to the GitHub API and downloads release assets.
type Client struct {
	HTTP *http.Client

	// API is the base URL of the GitHub REST API.
	API string

	// Token, if set, authenticates API requests. It is never sent
	// with downloads, which GitHub redirects to other hosts.
	Token string
}

// NewClient returns a client for BOLEROUP_GITHUB_API (or GitHub), using
// GITHUB_TOKEN if it is set.
func NewClient() *Client {
	api := os.Getenv("BOLEROUP_GITHUB_API")
	if api == "" {
		api = DefaultAPI
	}
	return &Client{
		HTTP:  &http.Client{},
		API:   strings.TrimSuffix(api, "/"),
		Token: os.Getenv("GITHUB_TOKEN"),
	}
}

// Latest returns the latest release of repo ("owner/name").
func (c *Client) Latest(ctx context.Context, repo string) (*Release, error) {
	var r Release
	if err := c.get(ctx, "/repos/"+repo+"/releases/latest", &r); err != nil {
		return nil, fmt.Errorf("%s: %w", repo, err)
	}
	return &r, nil
}

// Releases returns up to n of the newest published releases of repo.
func (c *Client) Releases(ctx context.Context, repo string, n int) ([]Release, error) {
	var all []Release
	if err := c.get(ctx, fmt.Sprintf("/repos/%s/releases?per_page=%d", repo, n), &all); err != nil {
		return nil, fmt.Errorf("%s: %w", repo, err)
	}
	var published []Release
	for _, r := range all {
		if !r.Draft {
			published = append(published, r)
		}
	}
	if len(published) == 0 {
		return nil, fmt.Errorf("%s: %w", repo, ErrNoRelease)
	}
	return published, nil
}

func (c *Client) get(ctx context.Context, path string, v any) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", c.API+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body := io.LimitReader(resp.Body, 16<<20)
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return ErrNoRelease
	case resp.StatusCode == http.StatusForbidden && resp.Header.Get("X-RateLimit-Remaining") == "0",
		resp.StatusCode == http.StatusTooManyRequests:
		return errors.New("GitHub API rate limit exceeded; set GITHUB_TOKEN or try again later")
	case resp.StatusCode != http.StatusOK:
		var e struct {
			Message string `json:"message"`
		}
		json.NewDecoder(body).Decode(&e)
		if e.Message == "" {
			e.Message = resp.Status
		}
		return fmt.Errorf("GitHub API: %s", e.Message)
	}
	return json.NewDecoder(body).Decode(v)
}
