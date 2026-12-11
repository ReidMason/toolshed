package cameraingester

import (
	"mime"
	"path"
	"strings"
)

const (
	reasonUnsupported = "unsupported"
	reasonThumbnail   = "thumbnail"
	reasonProxy       = "proxy"
)

func validIgnoreReason(r string) bool {
	return r == reasonUnsupported || r == reasonThumbnail || r == reasonProxy
}

var typeByExtension = map[string]string{
	".arw": "raw", ".srf": "raw", ".sr2": "raw",
	".jpg": "jpeg", ".jpeg": "jpeg",
	".hif": "hif", ".heif": "hif",
	".mp4": "mp4",
	".mov": "mov",
	".xml": "xml",
}

var typeByMime = map[string]string{
	"image/jpeg":      "jpeg",
	"image/heif":      "hif",
	"video/mp4":       "mp4",
	"video/quicktime": "mov",
	"text/xml":        "xml",
	"application/xml": "xml",
}

// classify returns the Media type of a card file, or an ignore reason when it is not Media.
func classify(filePath, contentType string) (mediaType, ignoreReason string) {
	for _, seg := range strings.Split(filePath, "/") {
		switch strings.ToUpper(seg) {
		case "THMBNL":
			return "", reasonThumbnail
		case "SUB":
			return "", reasonProxy
		}
	}
	if t, ok := typeByExtension[strings.ToLower(path.Ext(filePath))]; ok {
		return t, ""
	}
	if mt, _, err := mime.ParseMediaType(contentType); err == nil {
		if t, ok := typeByMime[mt]; ok {
			return t, ""
		}
		switch {
		case strings.HasPrefix(mt, "image/"):
			return "image", ""
		case strings.HasPrefix(mt, "video/"):
			return "video", ""
		}
	}
	return "", reasonUnsupported
}

// cleanMediaPath returns the normalised card-relative path, or false if it is
// empty, absolute, escapes upward or has empty segments.
func cleanMediaPath(p string) (string, bool) {
	if p == "" || strings.ContainsAny(p, "\\\x00") {
		return "", false
	}
	var kept []string
	for _, seg := range strings.Split(p, "/") {
		switch seg {
		case "", "..":
			return "", false
		case ".":
		default:
			kept = append(kept, seg)
		}
	}
	if len(kept) == 0 {
		return "", false
	}
	return strings.Join(kept, "/"), true
}
