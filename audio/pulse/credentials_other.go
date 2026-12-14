//go:build !linux

package pulse

import "net"

// writeWithCredentials writes a packet. Only Linux sends credentials with
// it; other systems rely on the cookie. The package builds on them for its
// tests.
func writeWithCredentials(socket net.Conn, packet []byte) error {
	_, err := socket.Write(packet)
	return err
}
