package app

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode"
)

func encodePack(pack Pack) (string, error) {
	data, err := json.Marshal(pack)
	if err != nil {
		return "", err
	}
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write(data); err != nil {
		return "", err
	}
	if err := writer.Close(); err != nil {
		return "", err
	}
	return packPrefix + base64.RawURLEncoding.EncodeToString(compressed.Bytes()), nil
}

func decodePack(code string) (Pack, error) {
	// Codes are pasted from chat clients that may wrap long lines.
	code = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, code)
	code = strings.TrimPrefix(code, packPrefix)
	if code == "" {
		return Pack{}, fmt.Errorf("empty pack code")
	}
	if len(code) > base64.RawURLEncoding.EncodedLen(maxPackBytes)+64 {
		return Pack{}, fmt.Errorf("pack code is too large")
	}
	compressed, err := base64.RawURLEncoding.DecodeString(code)
	if err != nil {
		return Pack{}, fmt.Errorf("decode pack code: %w", err)
	}
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return Pack{}, fmt.Errorf("decode pack code: %w", err)
	}
	defer reader.Close()

	var pack Pack
	if err := json.NewDecoder(io.LimitReader(reader, maxPackBytes+1)).Decode(&pack); err != nil {
		return Pack{}, fmt.Errorf("parse pack code: %w", err)
	}
	if err := validatePack(pack); err != nil {
		return Pack{}, err
	}
	return pack, nil
}

func packFilename(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "cure-pack"
	}
	name = strings.Map(func(r rune) rune {
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|', 0:
			return '-'
		}
		return r
	}, name)
	return name + ".json"
}

// safeProfileName turns an untrusted pack name into a valid profile name so a
// crafted pack cannot write outside the profiles directory.
func safeProfileName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.Map(func(r rune) rune {
		switch r {
		case '/', '\\', ':', 0:
			return '-'
		}
		return r
	}, name)
	if !validProfileName(name) {
		return "Imported pack"
	}
	return name
}
