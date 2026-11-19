package main

import (
	"log"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// Working out the real client IP behind a proxy (2026-11), for the per-IP
// attempt limits in authlimit.go.
//
// On Render the app never sees the visitor's connection directly: the
// request passes through Cloudflare and Render's own load balancer, and
// the visitor's address arrives in the X-Forwarded-For header. That
// header is a comma-separated chain. Each proxy APPENDS the address it
// received the request from, and Render does not remove whatever the
// visitor sent in the header to begin with. So the left side of the
// chain can be faked by anyone, and only the entries added by proxies we
// trust (the right side) can be believed.
//
// TRUSTED_PROXY_HOPS says how many entries at the right end to skip:
//
//	0  ignore the header and use the connection's own address. Right for
//	   local development, where nothing sits in front of the server.
//	N  skip the last N entries and take the one before them.
//
// On Render the chain is expected to look like "visitor, cloudflare-edge",
// so the value is 1. That shape comes from a community write-up, not from
// Render's documentation, which is why LOG_CLIENT_IP exists: set it once
// after a deploy, sign in, and compare the logged choice with your own
// public IP.
//
// If the chain is shorter than expected the connection's own address is
// used instead. That can only make the limit stricter (many visitors
// sharing one proxy address), never let a faked header pick the key.

func (s *Server) clientIP(r *http.Request) string {
	ip := clientIPFromRequest(r, s.ProxyHops)
	if s.LogClientIP {
		log.Printf("client-ip check: X-Forwarded-For=%q connection=%s hops=%d chosen=%s",
			strings.Join(r.Header.Values("X-Forwarded-For"), ", "), r.RemoteAddr, s.ProxyHops, ip)
	}
	return ip
}

func clientIPFromRequest(r *http.Request, hops int) string {
	remote := r.RemoteAddr
	if host, _, err := net.SplitHostPort(remote); err == nil {
		remote = host
	}
	if hops <= 0 {
		return limiterIPKey(remote)
	}

	var chain []string
	for _, header := range r.Header.Values("X-Forwarded-For") {
		for _, part := range strings.Split(header, ",") {
			if part = strings.TrimSpace(part); part != "" {
				chain = append(chain, part)
			}
		}
	}
	idx := len(chain) - 1 - hops
	if idx < 0 {
		return limiterIPKey(remote)
	}
	if _, err := netip.ParseAddr(chain[idx]); err != nil {
		return limiterIPKey(remote)
	}
	return limiterIPKey(chain[idx])
}

// limiterIPKey normalises an address for use as a limiter key. IPv4 is
// kept whole. IPv6 is cut to its /64, because one home or phone
// connection is normally handed a whole /64 and could otherwise get a
// fresh limit by switching to another address inside it.
func limiterIPKey(raw string) string {
	addr, err := netip.ParseAddr(raw)
	if err != nil {
		return raw
	}
	addr = addr.Unmap()
	if addr.Is4() {
		return addr.String()
	}
	prefix, err := addr.Prefix(64)
	if err != nil {
		return addr.String()
	}
	return prefix.String()
}
