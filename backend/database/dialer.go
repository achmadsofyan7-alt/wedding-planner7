package database

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
)

// resilientDialer keeps normal system DNS resolution as the primary path and
// falls back to public DNS resolvers when the local resolver fails (common on
// mobile/Termux connections that change network or wake from sleep).
type resilientDialer struct {
	primary net.Dialer
}

func (d *resilientDialer) Dial(network, address string) (net.Conn, error) {
	return d.DialContext(context.Background(), network, address)
}

func (d *resilientDialer) DialTimeout(network, address string, timeout time.Duration) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return d.DialContext(ctx, network, address)
}

func (d *resilientDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, splitErr := net.SplitHostPort(address)
	if splitErr != nil || net.ParseIP(host) != nil {
		return d.primary.DialContext(ctx, network, address)
	}
	// Resolve once and prefer IPv4. On mobile/Termux networks, IPv6 NAT64
	// addresses (64:ff9b::/96) often reset connections while IPv4 stays stable.
	ips := resolveOrderedIPs(ctx, host)
	if len(ips) == 0 {
		return d.primary.DialContext(ctx, network, address)
	}
	lastErr := error(nil)
	for _, ip := range ips {
		if ctx.Err() != nil {
			if lastErr != nil {
				return nil, lastErr
			}
			return nil, ctx.Err()
		}
		conn, err := d.primary.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
		lastErr = err
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("unable to resolve any address for host %s", host)
	}
	return nil, lastErr
}

func isDNSLookupError(err error) bool {
	if err == nil {
		return false
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return true
	}
	message := strings.ToLower(err.Error())
	for _, marker := range []string{
		"no such host",
		"server misbehaving",
		"temporary failure in name resolution",
		"name or service not known",
	} {
		if strings.Contains(message, marker) {
			return true
		}
	}
	return false
}

func resolveOrderedIPs(ctx context.Context, host string) []net.IP {
	lookupCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	addrs, err := net.DefaultResolver.LookupIPAddr(lookupCtx, host)
	cancel()
	if err == nil {
		if ips := orderIPs(addrs); len(ips) > 0 {
			return ips
		}
	}
	return lookupFallbackIPs(ctx, host)
}

func orderIPs(addrs []net.IPAddr) []net.IP {
	var ipv4, ipv6 []net.IP
	seen := map[string]bool{}
	for _, addr := range addrs {
		key := addr.IP.String()
		if seen[key] {
			continue
		}
		seen[key] = true
		if v4 := addr.IP.To4(); v4 != nil {
			ipv4 = append(ipv4, v4)
		} else {
			ipv6 = append(ipv6, addr.IP)
		}
	}
	return append(ipv4, ipv6...)
}

func lookupFallbackIPs(ctx context.Context, host string) []net.IP {
	for _, server := range []string{"1.1.1.1:53", "8.8.8.8:53"} {
		server := server
		resolver := &net.Resolver{
			PreferGo: true,
			Dial: func(dialCtx context.Context, network, _ string) (net.Conn, error) {
				dialer := net.Dialer{Timeout: 4 * time.Second}
				return dialer.DialContext(dialCtx, network, server)
			},
		}
		lookupCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
		addrs, err := resolver.LookupIPAddr(lookupCtx, host)
		cancel()
		if err != nil || len(addrs) == 0 {
			continue
		}
		if result := orderIPs(addrs); len(result) > 0 {
			return result
		}
	}
	return nil
}
