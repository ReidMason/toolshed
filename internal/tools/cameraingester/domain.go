// Package cameraingester holds the Camera Ingester domain: Imports, Cameras, Media and the stores behind them.
package cameraingester

import (
	cryptorand "crypto/rand"
	"encoding/hex"
	"strings"
)

// UnlabelledDirectory holds Imports not attributed to a Camera.
const UnlabelledDirectory = "unlabelled"

// NewID returns a random identifier for an Import or Camera.
func NewID() string {
	var b [12]byte
	_, _ = cryptorand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// UniqueDirectory derives a Camera directory from its name, disambiguated against existing Cameras.
func UniqueDirectory(name, id string, existing []Camera) string {
	slug := slugify(name)
	for _, c := range existing {
		if c.Directory == slug {
			return slug + "-" + id[:6]
		}
	}
	return slug
}

func slugify(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		if r < 128 && (r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
		} else {
			dash = true
		}
	}
	if b.Len() == 0 || b.String() == UnlabelledDirectory {
		return "camera"
	}
	return b.String()
}

// CoveredPaths counts the distinct card paths an Import has stored or skipped.
func CoveredPaths(imp Import) int {
	seen := map[string]struct{}{}
	for _, m := range imp.Media {
		seen[m.Path] = struct{}{}
	}
	for _, f := range imp.Skipped {
		seen[f.Path] = struct{}{}
	}
	return len(seen)
}

// StoredMatches returns verified Media in other Imports matching the card file's path, size and mtime.
func StoredMatches(imports []Import, exceptID, path string, size, modifiedAt int64) []Media {
	var out []Media
	for _, imp := range imports {
		if imp.ID == exceptID {
			continue
		}
		for _, m := range imp.Media {
			if m.Status == MediaVerified && m.Path == path && m.Size == size && m.ModifiedAt == modifiedAt && m.Hash != "" {
				out = append(out, m)
			}
		}
	}
	return out
}
