// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package archive unpacks the .tar.gz and .zip archives of Bolero releases.
package archive

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Extract unpacks the archive file into dir. The archive's format comes
// from name, its original file name. Only entries under the top-level
// directory strip are extracted, without that directory.
//
// Entries that would land outside dir, and links, are refused.
func Extract(file, name, dir, strip string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	switch {
	case strings.HasSuffix(name, ".tar.gz"), strings.HasSuffix(name, ".tgz"):
		return extractTarGz(file, dir, strip)
	case strings.HasSuffix(name, ".zip"):
		return extractZip(file, dir, strip)
	}
	return fmt.Errorf("unknown archive format: %s", name)
}

// target returns where the entry goes, or "" if it is outside strip.
func target(dir, entry, strip string) (string, error) {
	clean := path.Clean(strings.ReplaceAll(entry, `\`, "/"))
	if path.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") || strings.Contains(clean, ":") {
		return "", fmt.Errorf("archive entry %q is outside the archive", entry)
	}
	if strip != "" {
		rest, ok := strings.CutPrefix(clean, strip+"/")
		if !ok {
			return "", nil
		}
		clean = rest
	}
	return filepath.Join(dir, filepath.FromSlash(clean)), nil
}

func extractTarGz(file, dir, strip string) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		dst, err := target(dir, hdr.Name, strip)
		if err != nil {
			return err
		}
		if dst == "" {
			continue
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			err = os.MkdirAll(dst, 0o755)
		case tar.TypeReg:
			err = writeFile(dst, tr, hdr.FileInfo().Mode())
		case tar.TypeXGlobalHeader:
		default:
			err = fmt.Errorf("archive entry %q: unsupported type %q", hdr.Name, hdr.Typeflag)
		}
		if err != nil {
			return err
		}
	}
}

func extractZip(file, dir, strip string) error {
	zr, err := zip.OpenReader(file)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, zf := range zr.File {
		dst, err := target(dir, zf.Name, strip)
		if err != nil {
			return err
		}
		if dst == "" {
			continue
		}
		mode := zf.Mode()
		switch {
		case mode.IsDir():
			err = os.MkdirAll(dst, 0o755)
		case mode.IsRegular():
			err = writeZipFile(dst, zf)
		default:
			err = fmt.Errorf("archive entry %q: unsupported file mode %v", zf.Name, mode)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func writeZipFile(dst string, zf *zip.File) error {
	r, err := zf.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	return writeFile(dst, r, zf.Mode())
}

func writeFile(dst string, r io.Reader, mode fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode.Perm()|0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, r); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
