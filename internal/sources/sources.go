package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
)

const userAgent = "sprawl"

type fetcher func(context.Context, *http.Client, string) []string

var registry = map[string]fetcher{
	"crtsh":           crtsh,
	"crtname":         crtname,
	"certspotter":     certspotter,
	"subdomaincenter": subdomaincenter,
	"hackertarget":    hackertarget,
	"rapiddns":        rapiddns,
	"anubis":          anubis,
	"otx":             otx,
	"urlscan":         urlscan,
}

type keyedFetcher func(context.Context, *http.Client, string, string) []string

var keyedRegistry = map[string]keyedFetcher{
	"securitytrails": securitytrails,
	"virustotal":     virustotal,
}

func Names() []string {
	out := make([]string, 0, len(registry))
	for name := range registry {
		out = append(out, name)
	}
	return out
}

func KeyedNames() []string {
	out := make([]string, 0, len(keyedRegistry))
	for name := range keyedRegistry {
		out = append(out, name)
	}
	return out
}

func CollectKeyed(ctx context.Context, client *http.Client, domain string, keys map[string]string) map[string]bool {
	found := make(map[string]bool)
	for name, fetch := range keyedRegistry {
		key := keys[name]
		if key == "" {
			continue
		}
		for _, candidate := range fetch(ctx, client, domain, key) {
			normalized := normalize(candidate)
			if inScope(normalized, domain) {
				found[normalized] = true
			}
		}
	}
	return found
}

func getWithHeaders(ctx context.Context, client *http.Client, url string, headers map[string]string) ([]byte, bool) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false
	}
	request.Header.Set("User-Agent", userAgent)
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, false
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, false
	}
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, false
	}
	return data, true
}

func securitytrails(ctx context.Context, client *http.Client, domain, key string) []string {
	url := "https://api.securitytrails.com/v1/domain/" + domain + "/subdomains?children_only=false"
	data, ok := getWithHeaders(ctx, client, url, map[string]string{"APIKEY": key})
	if !ok {
		return nil
	}
	var parsed struct {
		Subdomains []string `json:"subdomains"`
	}
	if json.Unmarshal(data, &parsed) != nil {
		return nil
	}
	out := make([]string, 0, len(parsed.Subdomains))
	for _, prefix := range parsed.Subdomains {
		out = append(out, prefix+"."+domain)
	}
	return out
}

func virustotal(ctx context.Context, client *http.Client, domain, key string) []string {
	url := "https://www.virustotal.com/api/v3/domains/" + domain + "/subdomains?limit=1000"
	data, ok := getWithHeaders(ctx, client, url, map[string]string{"x-apikey": key})
	if !ok {
		return nil
	}
	var parsed struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if json.Unmarshal(data, &parsed) != nil {
		return nil
	}
	out := make([]string, 0, len(parsed.Data))
	for _, entry := range parsed.Data {
		out = append(out, entry.ID)
	}
	return out
}

func Collect(ctx context.Context, client *http.Client, domain string, enabled []string) map[string]bool {
	found := make(map[string]bool)
	results := make(chan []string, len(enabled))
	active := 0
	for _, name := range enabled {
		if source, ok := registry[name]; ok {
			active++
			go func(fn fetcher) {
				results <- fn(ctx, client, domain)
			}(source)
		}
	}
	for index := 0; index < active; index++ {
		for _, name := range <-results {
			normalized := normalize(name)
			if inScope(normalized, domain) {
				found[normalized] = true
			}
		}
	}
	return found
}

func normalize(name string) string {
	name = strings.TrimSpace(strings.ToLower(name))
	name = strings.TrimPrefix(name, "*.")
	return strings.TrimSuffix(name, ".")
}

func inScope(name, domain string) bool {
	return name == domain || strings.HasSuffix(name, "."+domain)
}

func get(ctx context.Context, client *http.Client, url string) ([]byte, bool) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false
	}
	request.Header.Set("User-Agent", userAgent)
	response, err := client.Do(request)
	if err != nil {
		return nil, false
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, false
	}
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, false
	}
	return data, true
}

func crtsh(ctx context.Context, client *http.Client, domain string) []string {
	data, ok := get(ctx, client, fmt.Sprintf("https://crt.sh/?q=%%25.%s&output=json", domain))
	if !ok {
		return nil
	}
	var entries []struct {
		NameValue string `json:"name_value"`
	}
	if json.Unmarshal(data, &entries) != nil {
		return nil
	}
	var out []string
	for _, entry := range entries {
		out = append(out, strings.Split(entry.NameValue, "\n")...)
	}
	return out
}

func crtname(ctx context.Context, client *http.Client, domain string) []string {
	data, ok := get(ctx, client, "https://crt.name/v1/search?apex="+domain)
	if !ok {
		return nil
	}
	return strings.Split(string(data), "\n")
}

func subdomaincenter(ctx context.Context, client *http.Client, domain string) []string {
	data, ok := get(ctx, client, "https://api.subdomain.center/?domain="+domain)
	if !ok {
		return nil
	}
	var out []string
	if json.Unmarshal(data, &out) != nil {
		return nil
	}
	return out
}

func certspotter(ctx context.Context, client *http.Client, domain string) []string {
	url := fmt.Sprintf("https://api.certspotter.com/v1/issuances?domain=%s&include_subdomains=true&expand=dns_names", domain)
	data, ok := get(ctx, client, url)
	if !ok {
		return nil
	}
	var entries []struct {
		DNSNames []string `json:"dns_names"`
	}
	if json.Unmarshal(data, &entries) != nil {
		return nil
	}
	var out []string
	for _, entry := range entries {
		out = append(out, entry.DNSNames...)
	}
	return out
}

func hackertarget(ctx context.Context, client *http.Client, domain string) []string {
	data, ok := get(ctx, client, "https://api.hackertarget.com/hostsearch/?q="+domain)
	if !ok {
		return nil
	}
	var out []string
	for _, line := range strings.Split(string(data), "\n") {
		parts := strings.SplitN(line, ",", 2)
		if len(parts) == 2 {
			out = append(out, parts[0])
		}
	}
	return out
}

var hostPattern = regexp.MustCompile(`[a-zA-Z0-9]([a-zA-Z0-9.-]*[a-zA-Z0-9])?`)

func rapiddns(ctx context.Context, client *http.Client, domain string) []string {
	data, ok := get(ctx, client, fmt.Sprintf("https://rapiddns.io/subdomain/%s?full=1", domain))
	if !ok {
		return nil
	}
	var out []string
	for _, cell := range strings.Split(string(data), "<td>") {
		end := strings.Index(cell, "</td>")
		if end <= 0 {
			continue
		}
		text := cell[:end]
		if strings.Contains(text, domain) {
			out = append(out, hostPattern.FindAllString(text, -1)...)
		}
	}
	return out
}

func anubis(ctx context.Context, client *http.Client, domain string) []string {
	data, ok := get(ctx, client, "https://jldc.me/anubis/subdomains/"+domain)
	if !ok {
		return nil
	}
	var out []string
	if json.Unmarshal(data, &out) != nil {
		return nil
	}
	return out
}

func otx(ctx context.Context, client *http.Client, domain string) []string {
	url := "https://otx.alienvault.com/api/v1/indicators/domain/" + domain + "/passive_dns"
	data, ok := get(ctx, client, url)
	if !ok {
		return nil
	}
	var parsed struct {
		PassiveDNS []struct {
			Hostname string `json:"hostname"`
		} `json:"passive_dns"`
	}
	if json.Unmarshal(data, &parsed) != nil {
		return nil
	}
	var out []string
	for _, entry := range parsed.PassiveDNS {
		out = append(out, entry.Hostname)
	}
	return out
}

func urlscan(ctx context.Context, client *http.Client, domain string) []string {
	url := "https://urlscan.io/api/v1/search/?q=domain:" + domain + "&size=1000"
	data, ok := get(ctx, client, url)
	if !ok {
		return nil
	}
	var parsed struct {
		Results []struct {
			Page struct {
				Domain string `json:"domain"`
			} `json:"page"`
		} `json:"results"`
	}
	if json.Unmarshal(data, &parsed) != nil {
		return nil
	}
	var out []string
	for _, entry := range parsed.Results {
		out = append(out, entry.Page.Domain)
	}
	return out
}
