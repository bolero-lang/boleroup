// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package archivetest writes archives for tests.
package archivetest

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"io/fs"
	"os"
	"strings"
	"testing"
)

// File is an archive entry: a regular file, or a symbolic link if Link
// is set.
type File struct {
	Name string
	Data string
	Mode fs.FileMode
	Link string
}

// Write writes a .tar.gz or .zip archive, chosen by the file name.
func Write(t *testing.T, file string, files []File) {
	t.Helper()
	if err := os.WriteFile(file, Bytes(t, file, files), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Bytes returns the content of a .tar.gz or .zip archive named name.
func Bytes(t *testing.T, name string, files []File) []byte {
	t.Helper()
	var buf bytes.Buffer
	var err error
	if strings.HasSuffix(name, ".zip") {
		err = writeZip(&buf, files)
	} else {
		err = writeTarGz(&buf, files)
	}
	if err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func writeTarGz(buf *bytes.Buffer, files []File) error {
	gz := gzip.NewWriter(buf)
	tw := tar.NewWriter(gz)
	for _, f := range files {
		hdr := &tar.Header{Name: f.Name, Mode: int64(f.Mode), Size: int64(len(f.Data)), Typeflag: tar.TypeReg}
		if f.Link != "" {
			hdr.Typeflag, hdr.Linkname, hdr.Size = tar.TypeSymlink, f.Link, 0
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if _, err := tw.Write([]byte(f.Data)); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}

func writeZip(buf *bytes.Buffer, files []File) error {
	zw := zip.NewWriter(buf)
	for _, f := range files {
		hdr := &zip.FileHeader{Name: f.Name, Method: zip.Deflate}
		hdr.SetMode(f.Mode)
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return err
		}
		if _, err := w.Write([]byte(f.Data)); err != nil {
			return err
		}
	}
	return zw.Close()
}
