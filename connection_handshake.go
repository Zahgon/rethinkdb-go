package rethinkdb

import (
	"bufio"
	"hash"
)

type HandshakeVersion int

const (
	HandshakeV1_0 HandshakeVersion = iota
	HandshakeV0_4
)

type connectionHandshake interface {
	Send() error
}

func (c *Connection) handshake(version HandshakeVersion) (connectionHandshake, error) {
	_ = "STUB: not implemented"
	return *new(connectionHandshake), nil
}

type connectionHandshakeV0_4 struct {
	conn *Connection
}

func (c *connectionHandshakeV0_4) Send() error {
	_ = "STUB: not implemented"
	// Send handshake request
	return nil
}

// Read handshake response

func (c *connectionHandshakeV0_4) writeHandshakeReq() error { _ = "STUB: not implemented"; return nil }

// Send the protocol version to the server as a 4-byte little-endian-encoded integer

// Send the length of the auth key to the server as a 4-byte little-endian-encoded integer

// Send the auth key as an ASCII string

// Send the protocol type as a 4-byte little-endian-encoded integer

func (c *connectionHandshakeV0_4) readHandshakeSuccess() error {
	_ = "STUB: not implemented"
	return nil
}

// convert to string and remove trailing NUL byte

// we failed authorization or something else terrible happened

const (
	handshakeV1_0_protocolVersionNumber = 0
	handshakeV1_0_authenticationMethod  = "SCRAM-SHA-256"
)

type connectionHandshakeV1_0 struct {
	conn   *Connection
	reader *bufio.Reader

	authMsg string
}

func (c *connectionHandshakeV1_0) Send() error { _ = "STUB: not implemented"; return nil }

// Generate client nonce

// Send client first message

// Read status

// Read server first message

// Check server nonce

// Generate proof

// Send client final message

// Read server final message

func (c *connectionHandshakeV1_0) writeFirstMessage(clientNonce string) error {
	_ = "STUB: not implemented"
	// Default username to admin if not set
	return nil
}

// Send the protocol version to the server as a 4-byte little-endian-encoded integer

// Send the auth message as an ASCII string

// Add null terminating byte

func (c *connectionHandshakeV1_0) checkServerVersions() error {
	_ = "STUB: not implemented"
	return nil
}

// Read status

func (c *connectionHandshakeV1_0) readFirstMessage() (i int64, salt []byte, serverNonce string, err error) {
	_ = "STUB: not implemented"
	return 0, nil, "", nil
}

// Read server message

// Parse authentication field

// Extract return values

func (c *connectionHandshakeV1_0) writeFinalMessage(serverNonce, clientProof string) error {
	_ = "STUB: not implemented"
	return nil
}

// Send the auth message as an ASCII string

// Add null terminating byte

func (c *connectionHandshakeV1_0) readFinalMessage(serverSignature string) error {
	_ = "STUB: not implemented"
	return nil
}

// Read server message

// Parse authentication field

// Validate server response

func (c *connectionHandshakeV1_0) writeData(data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *connectionHandshakeV1_0) readResponse() ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Strip null byte and return

func (c *connectionHandshakeV1_0) generateNonce() (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (c *connectionHandshakeV1_0) saltPassword(iter int64, salt []byte) []byte {
	_ = "STUB: not implemented"
	return nil
}

func (c *connectionHandshakeV1_0) calculateProof(saltedPass []byte, clientNonce, serverNonce string) string {
	_ = "STUB: not implemented"
	// Generate proof
	return ""
}

func (c *connectionHandshakeV1_0) serverSignature(saltedPass []byte) string {
	_ = "STUB: not implemented"
	return ""
}

func (c *connectionHandshakeV1_0) handshakeError(code int, message string) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *connectionHandshakeV1_0) hashFunc() func() hash.Hash {
	_ = "STUB: not implemented"
	return nil
}
