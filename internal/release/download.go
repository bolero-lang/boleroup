// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package release

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// ChecksumsAsset is the name of the asset listing the SHA-256 checksum of
// every other asset, in the format of sha256sum.
const ChecksumsAsset = "SHA256SUMS"

// Progress receives the number of bytes downloaded so far, and the total
// (0 if unknown).
type Progress func(done, total int64)

// Download saves asset as dir/<asset name> and checks it against the
// release's SHA256SUMS. Releases without SHA256SUMS, and assets it does not
// list, are refused.
func (c *Client) Download(ctx context.Context, rel *Release, asset Asset, dir string, progress Progress) (string, error) {
	sums, err := c.checksums(ctx, rel)
	if err != nil {
		return "", err
	}
	want, ok := sums[asset.Name]
	if !ok {
		return "", fmt.Errorf("%s of release %s does not list %s", ChecksumsAsset, rel.Tag, asset.Name)
	}

	resp, err := c.download(ctx, asset.URL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	path := filepath.Join(dir, asset.Name)
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	total := max(resp.ContentLength, asset.Size, 0)
	_, err = io.Copy(io.MultiWriter(f, h), &progressReader{r: resp.Body, total: total, progress: progress})
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		if got := hex.EncodeToString(h.Sum(nil)); got != want {
			err = fmt.Errorf("checksum mismatch for %s: got %s, want %s", asset.Name, got, want)
		}
	}
	if err != nil {
		os.Remove(path)
		return "", fmt.Errorf("downloading %s: %w", asset.Name, err)
	}
	return path, nil
}

func (c *Client) checksums(ctx context.Context, rel *Release) (map[string]string, error) {
	asset, ok := rel.Asset(ChecksumsAsset)
	if !ok {
		return nil, fmt.Errorf("release %s has no %s, so its downloads cannot be verified", rel.Tag, ChecksumsAsset)
	}
	resp, err := c.download(ctx, asset.URL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return ParseChecksums(io.LimitReader(resp.Body, 1<<20))
}

func (c *Client) download(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return resp, nil
}

// ParseChecksums reads sha256sum output: lines of a hex digest, white
// space, and a file name (marked with '*' in binary mode).
func ParseChecksums(r io.Reader) (map[string]string, error) {
	sums := make(map[string]string)
	s := bufio.NewScanner(r)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" {
			continue
		}
		sum, name, ok := strings.Cut(line, " ")
		name = strings.TrimPrefix(strings.TrimSpace(name), "*")
		if _, err := hex.DecodeString(sum); !ok || err != nil || len(sum) != 2*sha256.Size || name == "" {
			return nil, fmt.Errorf("malformed %s line: %q", ChecksumsAsset, line)
		}
		sums[name] = strings.ToLower(sum)
	}
	return sums, s.Err()
}

type progressReader struct {
	r        io.Reader
	done     int64
	total    int64
	progress Progress
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.done += int64(n)
	if p.progress != nil {
		p.progress(p.done, p.total)
	}
	return n, err
}
