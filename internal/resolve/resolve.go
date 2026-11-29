package resolve

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net"
	"sync/atomic"
	"time"
)

type Resolver struct {
	resolver *net.Resolver
	timeout  time.Duration
}

func New(servers []string, timeout time.Duration) *Resolver {
	if len(servers) == 0 {
		return &Resolver{resolver: net.DefaultResolver, timeout: timeout}
	}
	var counter uint32
	dialer := func(ctx context.Context, network, address string) (net.Conn, error) {
		server := servers[int(atomic.AddUint32(&counter, 1))%len(servers)]
		base := net.Dialer{Timeout: timeout}
		return base.DialContext(ctx, "udp", net.JoinHostPort(server, "53"))
	}
	return &Resolver{
		resolver: &net.Resolver{PreferGo: true, Dial: dialer},
		timeout:  timeout,
	}
}

func (r *Resolver) IPs(ctx context.Context, host string) []string {
	child, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	addresses, err := r.resolver.LookupHost(child, host)
	if err != nil {
		return nil
	}
	return addresses
}

func (r *Resolver) Wildcard(ctx context.Context, domain string) map[string]bool {
	set := make(map[string]bool)
	for index := 0; index < 3; index++ {
		for _, ip := range r.IPs(ctx, randomLabel()+"."+domain) {
			set[ip] = true
		}
	}
	return set
}

func IsWildcard(ips []string, wildcard map[string]bool) bool {
	if len(wildcard) == 0 || len(ips) == 0 {
		return false
	}
	for _, ip := range ips {
		if !wildcard[ip] {
			return false
		}
	}
	return true
}

func randomLabel() string {
	buffer := make([]byte, 8)
	if _, err := rand.Read(buffer); err != nil {
		return "zzqxryprobe"
	}
	return "s" + hex.EncodeToString(buffer)
}
