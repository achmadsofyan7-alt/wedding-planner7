package database

import (
	"context"
	"errors"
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
	conn, err := d.primary.DialContext(ctx, network, address)
	if err == nil {
		return conn, nil
	}
	if !isDNSLookupError(err) {
		return nil, err
	}
	host, port, splitErr := net.SplitHostPort(address)
	if splitErr != nil || net.ParseIP(host) != nil {
		return nil, err
	}
	ips := lookupFallbackIPs(ctx, host)
	if len(ips) == 0 {
		return nil, err
	}
	lastErr := err
	for _, ip := range ips {
		if ctx.Err() != nil {
			lastErr = ctx.Err()
			break
		}
		conn, dialErr := d.primary.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if dialErr == nil {
			return conn, nil
		}
		lastErr = dialErr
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
		result := append(ipv4, ipv6...)
		if len(result) > 0 {
			return result
		}
	}
	return nil
}
