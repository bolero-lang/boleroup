// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package release

import (
	"regexp"
	"strings"
)

// commitTag matches compiler release tags: the Go release Bolero is based
// on and the full commit hash, as in go1.27.5-ab577786a0d2937a….
var commitTag = regexp.MustCompile(`^(.+)-([0-9a-f]{40})$`)

// Version returns the version a release tag names.
//
// Compiler tags keep 12 digits of the commit hash: go1.27.5-ab577786a0d2.
// That is the name of the toolchain's directory, which must stay short
// because Windows limits path lengths. Tags of one component of a
// repository lose the component's name: bolerols/v0.25.3 is v0.25.3.
// Other tags are returned unchanged.
func Version(tag string) string {
	if _, v, ok := strings.Cut(tag, "/"); ok {
		tag = v
	}
	if m := commitTag.FindStringSubmatch(tag); m != nil {
		return m[1] + "-" + m[2][:12]
	}
	return tag
}

// SemVer returns a "vX.Y.Z" tag without its "v".
func SemVer(tag string) string {
	return strings.TrimPrefix(tag, "v")
}
