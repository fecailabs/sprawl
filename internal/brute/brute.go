package brute

import (
	"bufio"
	"os"
	"strings"
)

func Words(path string) []string {
	if path == "" {
		return parse(wordlistData)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return parse(wordlistData)
	}
	return parse(string(data))
}

func parse(text string) []string {
	seen := make(map[string]bool)
	var out []string
	scanner := bufio.NewScanner(strings.NewReader(text))
	for scanner.Scan() {
		word := strings.TrimSpace(strings.ToLower(scanner.Text()))
		if word == "" || strings.HasPrefix(word, "#") || seen[word] {
			continue
		}
		seen[word] = true
		out = append(out, word)
	}
	return out
}
