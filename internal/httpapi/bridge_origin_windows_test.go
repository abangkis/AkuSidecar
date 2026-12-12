//go:build windows

package httpapi

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

func bridgeExtensionOrigin(bridgePath string) (string, error) {
	manifest, err := os.ReadFile(filepath.Join(bridgePath, "manifest.json"))
	if err != nil {
		return "", err
	}
	var value struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(manifest, &value); err != nil || value.Key == "" {
		return "", errors.New("packaged Bridge manifest key is unavailable")
	}
	publicKey, err := base64.StdEncoding.DecodeString(value.Key)
	if err != nil {
		return "", errors.New("packaged Bridge manifest key is invalid")
	}
	hash := sha256.Sum256(publicKey)
	const alphabet = "abcdefghijklmnop"
	id := make([]byte, 32)
	for i, b := range hash[:16] {
		id[2*i], id[2*i+1] = alphabet[b>>4], alphabet[b&0x0f]
	}
	return "chrome-extension://" + string(id), nil
}
