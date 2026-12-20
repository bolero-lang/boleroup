// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package fakegh is a fake GitHub releases API for tests.
package fakegh

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bolero-lang/boleroup/internal/release"
)

// Server serves releases of fake repositories.
type Server struct {
	*httptest.Server
	releases map[string][]release.Release // newest first
	files    map[string][]byte
}

// New starts a server that stops when the test ends.
func New(t *testing.T) *Server {
	s := &Server{releases: make(map[string][]release.Release), files: make(map[string][]byte)}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.Close)
	return s
}

// Client returns a client of the server.
func (s *Server) Client() *release.Client {
	return &release.Client{HTTP: s.Server.Client(), API: s.URL}
}

// Publish adds a release of repo with the given assets, and a SHA256SUMS
// listing them. It becomes the latest release.
func (s *Server) Publish(repo, tag string, assets map[string][]byte) {
	rel := release.Release{Tag: tag, Name: tag, Published: time.Date(2026, 12, 20, 18, len(s.releases[repo]), 0, 0, time.UTC)}
	var sums strings.Builder
	for name, data := range assets {
		sum := sha256.Sum256(data)
		fmt.Fprintf(&sums, "%s  %s\n", hex.EncodeToString(sum[:]), name)
		rel.Assets = append(rel.Assets, s.add(repo, tag, name, data))
	}
	rel.Assets = append(rel.Assets, s.add(repo, tag, release.ChecksumsAsset, []byte(sums.String())))
	s.releases[repo] = append([]release.Release{rel}, s.releases[repo]...)
}

// Replace changes the content of an asset without updating SHA256SUMS.
func (s *Server) Replace(repo, tag, name string, data []byte) {
	s.files[assetPath(repo, tag, name)] = data
}

func (s *Server) add(repo, tag, name string, data []byte) release.Asset {
	p := assetPath(repo, tag, name)
	s.files[p] = data
	return release.Asset{Name: name, URL: s.URL + p, Size: int64(len(data))}
}

func assetPath(repo, tag, name string) string {
	return "/download/" + repo + "/" + tag + "/" + name
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	if data, ok := s.files[r.URL.Path]; ok {
		w.Write(data)
		return
	}
	path, ok := strings.CutPrefix(r.URL.Path, "/repos/")
	if !ok {
		http.NotFound(w, r)
		return
	}
	if repo, ok := strings.CutSuffix(path, "/releases/latest"); ok {
		rels := s.releases[repo]
		if len(rels) == 0 {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(rels[0])
		return
	}
	if repo, ok := strings.CutSuffix(path, "/releases"); ok {
		json.NewEncoder(w).Encode(s.releases[repo])
		return
	}
	http.NotFound(w, r)
}
