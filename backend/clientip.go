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
// request arrives through Render's own proxy (the connection itself comes
// from [::1]), and the visitor's address arrives in the X-Forwarded-For
// header. That header is a comma-separated chain. Each proxy APPENDS the
// address it received the request from, and nothing removes whatever the
// visitor sent in the header to begin with. So the left side of the chain
// can be faked by anyone, and only the entries added by proxies we trust
// (the right end) can be believed.
//
// TRUSTED_PROXY_HOPS is how many trusted proxies add an entry, counted
// from the right. The visitor is the entry the outermost of them added:
//
//	0  ignore the header and use the connection's own address. Right for
//	   local development, where nothing sits in front of the server.
//	1  the last entry.
//	N  the Nth entry from the right.
//
// Render, checked on the live site with LOG_CLIENT_IP on 2026-11-19: the
// connection comes from [::1] and the header looks like
//
//	visitor, cloudflare-edge (172.x), render-internal (10.x)
//
// Cloudflare added the visitor, Render's network added Cloudflare, and
// Render's local proxy added its own internal address. Three trusted
// hops, so the value on Render is 3. A faked header only adds entries in
// front of the visitor, so counting 3 from the right still lands on the
// real address.
//
// If Render changes its setup, re-check with LOG_CLIENT_IP. Too high a
// number falls back to the shared connection address below. Too low a
// number picks a Cloudflare or Render address, shared by many visitors.
// Neither lets a faked header choose the key.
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
	idx := len(chain) - hops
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
