package enum

import (
	"context"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/fecailabs/sprawl/internal/resolve"
	"github.com/fecailabs/sprawl/internal/sources"
)

type Result struct {
	Subdomain string   `json:"subdomain"`
	IPs       []string `json:"ips,omitempty"`
}

type Options struct {
	Passive     bool
	Brute       bool
	Resolve     bool
	Concurrency int
	Timeout     time.Duration
	Resolvers   []string
	Words       []string
	Sources     []string
}

func Run(ctx context.Context, httpClient *http.Client, domain string, options Options) []Result {
	candidates := make(map[string]bool)
	if options.Passive {
		for name := range sources.Collect(ctx, httpClient, domain, options.Sources) {
			candidates[name] = true
		}
	}
	if options.Brute {
		for _, word := range options.Words {
			candidates[word+"."+domain] = true
		}
	}

	if !options.Resolve {
		return sortResults(passiveResults(candidates))
	}

	resolver := resolve.New(options.Resolvers, options.Timeout)
	wildcard := resolver.Wildcard(ctx, domain)
	return sortResults(resolveAll(ctx, resolver, candidates, wildcard, options.Concurrency))
}

func passiveResults(candidates map[string]bool) []Result {
	out := make([]Result, 0, len(candidates))
	for name := range candidates {
		out = append(out, Result{Subdomain: name})
	}
	return out
}

func resolveAll(ctx context.Context, resolver *resolve.Resolver, candidates map[string]bool, wildcard map[string]bool, concurrency int) []Result {
	if concurrency < 1 {
		concurrency = 1
	}
	names := make([]string, 0, len(candidates))
	for name := range candidates {
		names = append(names, name)
	}

	semaphore := make(chan struct{}, concurrency)
	var mutex sync.Mutex
	var waitGroup sync.WaitGroup
	var out []Result

	for _, name := range names {
		waitGroup.Add(1)
		semaphore <- struct{}{}
		go func(host string) {
			defer waitGroup.Done()
			defer func() { <-semaphore }()
			ips := resolver.IPs(ctx, host)
			if len(ips) == 0 || resolve.IsWildcard(ips, wildcard) {
				return
			}
			sort.Strings(ips)
			mutex.Lock()
			out = append(out, Result{Subdomain: host, IPs: ips})
			mutex.Unlock()
		}(name)
	}
	waitGroup.Wait()
	return out
}

func sortResults(results []Result) []Result {
	sort.Slice(results, func(a, b int) bool {
		return results[a].Subdomain < results[b].Subdomain
	})
	return results
}
