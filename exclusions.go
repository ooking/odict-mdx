package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func excludedWords(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var reasons map[string]string
	if err := json.Unmarshal(data, &reasons); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if reasons == nil {
		return nil, fmt.Errorf("%s must contain a JSON object", path)
	}
	words := make([]string, 0, len(reasons))
	for word, reason := range reasons {
		if word == "" || strings.TrimSpace(word) != word || strings.TrimSpace(reason) == "" {
			return nil, fmt.Errorf("%s: invalid headword or missing reason for %q", path, word)
		}
		words = append(words, word)
	}
	return words, nil
}
