package storage

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/tylosolution/platform/internal/config"
)

var (
	ErrUnsupportedFileType = errors.New("unsupported or mismatched file type")
	ErrFileTooLarge        = errors.New("file exceeds maximum allowed size")
	ErrInvalidStorageKey   = errors.New("invalid storage key")
)

// Adapter provides private local document storage and short-lived signed access verification.
type Adapter struct {
	localRoot  string
	signSecret []byte
}

func NewAdapter(cfg *config.Config) (*Adapter, error) {
	root := cfg.StorageLocalRoot
	if root == "" {
		root = "./storage_data"
	}
	if err := os.MkdirAll(root, 0o750); err != nil {
		return nil, fmt.Errorf("create storage root: %w", err)
	}
	return &Adapter{
		localRoot:  root,
		signSecret: []byte(cfg.SessionSecret),
	}, nil
}

// ValidateAndPut validates extension, size, and magic bytes, then stores the object under a random non-guessable key.
func (a *Adapter) ValidateAndPut(category, originalFilename string, data []byte, allowedExts []string, maxBytes int64) (storageKey, detectedMime, checksum string, err error) {
	if int64(len(data)) == 0 {
		return "", "", "", errors.New("file cannot be empty")
	}
	if maxBytes > 0 && int64(len(data)) > maxBytes {
		return "", "", "", ErrFileTooLarge
	}

	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(originalFilename)), ".")
	if len(allowedExts) > 0 {
		allowed := false
		for _, e := range allowedExts {
			if strings.ToLower(strings.TrimPrefix(e, ".")) == ext {
				allowed = true
				break
			}
		}
		if !allowed {
			return "", "", "", ErrUnsupportedFileType
		}
	}

	detectedMime = http.DetectContentType(data)
	if !matchesAllowedMagic(ext, detectedMime, data) {
		return "", "", "", ErrUnsupportedFileType
	}

	var rnd [16]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return "", "", "", err
	}
	safeCategory := sanitizeSegment(category)
	storageKey = fmt.Sprintf("%s/%s.%s", safeCategory, hex.EncodeToString(rnd[:]), ext)

	sum := sha256.Sum256(data)
	checksum = hex.EncodeToString(sum[:])

	if err := a.PutRaw(storageKey, data); err != nil {
		return "", "", "", err
	}
	return storageKey, detectedMime, checksum, nil
}

// PutRaw writes generated artifacts (certificates, offer letters, receipts) directly to private storage.
func (a *Adapter) PutRaw(storageKey string, data []byte) error {
	clean, err := a.safePath(storageKey)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(clean), 0o750); err != nil {
		return err
	}
	return os.WriteFile(clean, data, 0o640)
}

// Get reads private object bytes after path traversal verification.
func (a *Adapter) Get(storageKey string) ([]byte, error) {
	clean, err := a.safePath(storageKey)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(clean)
}

// SignDownloadToken generates a short-lived HMAC-signed token scoped to a storage key and user ID.
func (a *Adapter) SignDownloadToken(storageKey, userID string, ttl time.Duration) string {
	exp := time.Now().UTC().Add(ttl).Unix()
	payload := fmt.Sprintf("%s|%s|%d", storageKey, userID, exp)
	mac := hmac.New(sha256.New, a.signSecret)
	mac.Write([]byte(payload))
	sig := hex.EncodeToString(mac.Sum(nil))
	return fmt.Sprintf("%d.%s", exp, sig)
}

// VerifyDownloadToken validates a signed download token.
func (a *Adapter) VerifyDownloadToken(storageKey, userID, token string) bool {
	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 {
		return false
	}
	exp, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || time.Now().UTC().Unix() > exp {
		return false
	}
	payload := fmt.Sprintf("%s|%s|%d", storageKey, userID, exp)
	mac := hmac.New(sha256.New, a.signSecret)
	mac.Write([]byte(payload))
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(parts[1]))
}

func (a *Adapter) safePath(storageKey string) (string, error) {
	if storageKey == "" || strings.Contains(storageKey, "..") {
		return "", ErrInvalidStorageKey
	}
	rel := filepath.FromSlash(strings.TrimLeft(storageKey, "/"))
	absRoot, err := filepath.Abs(a.localRoot)
	if err != nil {
		return "", err
	}
	target := filepath.Join(absRoot, rel)
	if !strings.HasPrefix(target, absRoot+string(filepath.Separator)) && target != absRoot {
		return "", ErrInvalidStorageKey
	}
	return target, nil
}

func sanitizeSegment(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "misc"
	}
	return b.String()
}

func matchesAllowedMagic(ext, mime string, data []byte) bool {
	switch ext {
	case "pdf":
		return bytes.HasPrefix(data, []byte("%PDF-")) || strings.Contains(mime, "pdf")
	case "zip", "docx":
		// DOCX is a ZIP container starting with PK\x03\x04
		return bytes.HasPrefix(data, []byte("PK\x03\x04")) || strings.Contains(mime, "zip")
	case "png":
		return bytes.HasPrefix(data, []byte{0x89, 0x50, 0x4E, 0x47})
	case "jpg", "jpeg":
		return bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF})
	case "txt", "md", "sql":
		return strings.HasPrefix(mime, "text/plain")
	default:
		return false
	}
}

// ReadUpload reads bounded bytes from an uploaded multipart file.
func ReadUpload(r io.Reader, maxBytes int64) ([]byte, error) {
	lr := io.LimitReader(r, maxBytes+1)
	b, err := io.ReadAll(lr)
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > maxBytes {
		return nil, ErrFileTooLarge
	}
	return b, nil
}
