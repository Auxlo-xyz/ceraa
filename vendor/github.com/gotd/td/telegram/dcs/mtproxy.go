package dcs

import (
	"io"

	"github.com/go-faster/errors"
)

// MTProxyOptions is MTProxy resolver creation options.
type MTProxyOptions struct {
	// Dial specifies the dial function for creating unencrypted TCP connections.
	// If Dial is nil, then the resolver dials using package net.
	Dial DialFunc
	// Network to use. Defaults to "tcp"
	Network string
	// Random source for MTProxy obfuscator. Kept for signature compatibility
	// with upstream gotd.
	Rand io.Reader
}

// MTProxy creates MTProxy obfuscated DC resolver.
//
// This build does not ship MTProxy support: ceraa connects to Telegram DCs
// directly, so the resolver always fails rather than pretending it can dial
// a proxy it cannot speak to.
func MTProxy(addr string, secret []byte, opts MTProxyOptions) (Resolver, error) {
	return nil, errors.Errorf("MTProxy support is not included in this build")
}
