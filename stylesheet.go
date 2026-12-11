package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
)

// Sample and full dictionaries share the same stylesheet in an output directory.
// Each invocation owns its staging directory, so readers always see a complete file.
func publishStyle(css []byte, dir, staging string) error {
	target := filepath.Join(dir, "ODict.css")
	current, err := os.ReadFile(target)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err == nil && bytes.Equal(css, current) {
		return nil
	}
	staged := filepath.Join(staging, "ODict.css")
	if err = os.WriteFile(staged, css, 0644); err != nil {
		return err
	}
	return os.Rename(staged, target)
}
