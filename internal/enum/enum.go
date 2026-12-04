package enum

import (
	"context"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/fecailabs/sprawl/internal/mutate"
	"github.com/fecailabs/sprawl/internal/probe"
	"github.com/fecailabs/sprawl/internal/resolve"
	"github.com/fecailabs/sprawl/internal/sources"
)

type Result struct {
	Subdomain string   `json:"subdomain"`
	IPs       []string `json:"ips,omitempty"`
	Status    int      `json:"status,omitempty"`
	Title     string   `json:"title,omitempty"`
	URL       string   `json:"url,omitempty"`
}

type Options struct {
	Passive     bool
	Brute       bool
	Resolve     bool
	Recursive   bool
	Permute     bool
	Probe       bool
	Depth       int
	Concurrency int
	Timeout     time.Duration
	Resolvers   []string
	Trusted     []string
	Words       []string
	Sources     []string
	Keys        map[string]string
}

func Run(ctx context.Context, httpClient *http.Client, domain string, options Options) []Result {
	candidates := make(map[string]bool)
	if options.Passive {
		for name := range sources.Collect(ctx, httpClient, domain, options.Sources) {
			candidates[name] = true
		}
		if len(options.Keys) > 0 {
			for name := range sources.CollectKeyed(ctx, httpClient, domain, options.Keys) {
				candidates[name] = true
			}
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

	resolved := make(map[string]Result)
	resolvePass(ctx, resolver, keys(candidates), wildcard, options.Concurrency, resolved)

	if options.Recursive && options.Brute && options.Depth > 0 {
		frontier := hostsOf(resolved)
		for level := 0; level < options.Depth; level++ {
			var next []string
			for _, host := range frontier {
				for _, word := range options.Words {
					next = append(next, word+"."+host)
				}
			}
			added := resolvePass(ctx, resolver, next, wildcard, options.Concurrency, resolved)
			if len(added) == 0 {
				break
			}
			frontier = added
		}
	}

	if options.Permute {
		perms := mutate.Candidates(hostsOf(resolved), domain)
		resolvePass(ctx, resolver, perms, wildcard, options.Concurrency, resolved)
	}

	if len(options.Trusted) > 0 {
		trusted := resolve.New(options.Trusted, options.Timeout)
		trustedWildcard := trusted.Wildcard(ctx, domain)
		validatePass(ctx, trusted, resolved, trustedWildcard, options.Concurrency)
	}

	if options.Probe {
		probePass(ctx, httpClient, resolved, options.Concurrency)
	}

	out := make([]Result, 0, len(resolved))
	for _, result := range resolved {
		out = append(out, result)
	}
	return sortResults(out)
}

func keys(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for name := range set {
		out = append(out, name)
	}
	return out
}

func hostsOf(resolved map[string]Result) []string {
	out := make([]string, 0, len(resolved))
	for host := range resolved {
		out = append(out, host)
	}
	return out
}

func resolvePass(ctx context.Context, resolver *resolve.Resolver, names []string, wildcard map[string]bool, concurrency int, resolved map[string]Result) []string {
	todo := make([]string, 0, len(names))
	seen := make(map[string]bool)
	for _, name := range names {
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		if _, ok := resolved[name]; ok {
			continue
		}
		todo = append(todo, name)
	}
	results := resolveNames(ctx, resolver, todo, wildcard, concurrency)
	var added []string
	for _, result := range results {
		if _, ok := resolved[result.Subdomain]; !ok {
			resolved[result.Subdomain] = result
			added = append(added, result.Subdomain)
		}
	}
	return added
}

func passiveResults(candidates map[string]bool) []Result {
	out := make([]Result, 0, len(candidates))
	for name := range candidates {
		out = append(out, Result{Subdomain: name})
	}
	return out
}

func resolveNames(ctx context.Context, resolver *resolve.Resolver, names []string, wildcard map[string]bool, concurrency int) []Result {
	if concurrency < 1 {
		concurrency = 1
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

func validatePass(ctx context.Context, resolver *resolve.Resolver, resolved map[string]Result, wildcard map[string]bool, concurrency int) {
	if concurrency < 1 {
		concurrency = 1
	}
	hosts := hostsOf(resolved)
	semaphore := make(chan struct{}, concurrency)
	var mutex sync.Mutex
	var waitGroup sync.WaitGroup
	var drop []string
	for _, host := range hosts {
		waitGroup.Add(1)
		semaphore <- struct{}{}
		go func(name string) {
			defer waitGroup.Done()
			defer func() { <-semaphore }()
			ips := resolver.IPs(ctx, name)
			if len(ips) == 0 || resolve.IsWildcard(ips, wildcard) {
				mutex.Lock()
				drop = append(drop, name)
				mutex.Unlock()
			}
		}(host)
	}
	waitGroup.Wait()
	for _, name := range drop {
		delete(resolved, name)
	}
}

func probePass(ctx context.Context, client *http.Client, resolved map[string]Result, concurrency int) {
	if concurrency < 1 {
		concurrency = 1
	}
	hosts := hostsOf(resolved)
	semaphore := make(chan struct{}, concurrency)
	var mutex sync.Mutex
	var waitGroup sync.WaitGroup
	for _, host := range hosts {
		waitGroup.Add(1)
		semaphore <- struct{}{}
		go func(name string) {
			defer waitGroup.Done()
			defer func() { <-semaphore }()
			result, ok := probe.Check(ctx, client, name)
			if !ok {
				return
			}
			mutex.Lock()
			entry := resolved[name]
			entry.Status = result.Status
			entry.Title = result.Title
			entry.URL = result.URL
			resolved[name] = entry
			mutex.Unlock()
		}(host)
	}
	waitGroup.Wait()
}

func sortResults(results []Result) []Result {
	sort.Slice(results, func(a, b int) bool {
		return results[a].Subdomain < results[b].Subdomain
	})
	return results
}
