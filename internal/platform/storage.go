package platform

import (
	"errors"
	"path/filepath"
	"strings"
)

var ErrUnsafeObjectName = errors.New("unsafe object name")

func SafeObjectPath(root, name string) (string, error) {
	clean := filepath.Clean(name)
	if filepath.IsAbs(clean) || strings.HasPrefix(clean, "..") {
		return "", ErrUnsafeObjectName
	}
	return filepath.Join(root, clean), nil
}
