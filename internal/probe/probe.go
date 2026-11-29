package probe

import (
	"context"
	"io"
	"net/http"
	"regexp"
	"strings"
)

type Result struct {
	Status int
	Title  string
	URL    string
}

var titlePattern = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

func Check(ctx context.Context, client *http.Client, host string) (Result, bool) {
	for _, scheme := range []string{"https://", "http://"} {
		url := scheme + host
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			continue
		}
		request.Header.Set("User-Agent", "sprawl")
		response, err := client.Do(request)
		if err != nil {
			continue
		}
		body, _ := io.ReadAll(io.LimitReader(response.Body, 65536))
		response.Body.Close()
		return Result{Status: response.StatusCode, Title: title(body), URL: url}, true
	}
	return Result{}, false
}

func title(body []byte) string {
	match := titlePattern.FindSubmatch(body)
	if match == nil {
		return ""
	}
	text := strings.TrimSpace(string(match[1]))
	text = strings.Join(strings.Fields(text), " ")
	if len(text) > 80 {
		text = text[:80] + "..."
	}
	return text
}
