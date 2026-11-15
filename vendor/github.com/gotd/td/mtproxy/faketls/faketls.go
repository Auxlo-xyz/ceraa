package faketls

import (
	"io"

	"github.com/go-faster/errors"

	"github.com/gotd/td/mtproxy"
)

// FakeTLS implements FakeTLS obfuscation protocol.
//
// This build stubs FakeTLS out: the fake-TLS mtproto-proxy transport only
// matters when the client dials through an MTProto proxy, and ceraa has no
// proxy plumbing, so the whole uTLS/brotli dependency chain was cut for
// binary size (ceraa audit 2026-11-15, item 1). The type and constructor
// stay so mtproxy/obfuscator keeps compiling unchanged.
type FakeTLS struct {
	conn io.ReadWriter
}

// NewFakeTLS creates new FakeTLS.
func NewFakeTLS(_ io.Reader, conn io.ReadWriter) *FakeTLS {
	return &FakeTLS{conn: conn}
}

// Handshake performs FakeTLS handshake.
func (o *FakeTLS) Handshake(protocol [4]byte, dc int, s mtproxy.Secret) error {
	return errors.Errorf("faketls: stubbed out of this build, mtproto proxy fake-tls transport unavailable (dc %d)", dc)
}

// Write implements io.Writer.
func (o *FakeTLS) Write(b []byte) (n int, err error) {
	return o.conn.Write(b)
}

// Read implements io.Reader.
func (o *FakeTLS) Read(b []byte) (n int, err error) {
	return o.conn.Read(b)
}
