// Package obfuscator contains some MTProxy obfuscation utilities.
package obfuscator

import (
	"io"

	"github.com/go-faster/errors"

	"github.com/gotd/td/mtproxy"
)

// Obfuscator represents MTProxy obfuscator.
type Obfuscator interface {
	io.ReadWriter
	Handshake(protocol [4]byte, dc int, s mtproxy.Secret) error
}

// tlsStub stands in for the FakeTLS obfuscator, which is not compiled into
// this build: FakeTLS obfuscation is only reachable through MTProxy secret
// handshakes this binary does not ship.
type tlsStub struct{}

func (tlsStub) Read([]byte) (int, error) {
	return 0, errors.New("FakeTLS obfuscation is not included in this build")
}

func (tlsStub) Write([]byte) (int, error) {
	return 0, errors.New("FakeTLS obfuscation is not included in this build")
}

func (tlsStub) Handshake([4]byte, int, mtproxy.Secret) error {
	return errors.New("FakeTLS obfuscation is not included in this build")
}
