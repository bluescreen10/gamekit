//go:build linux

package pulse

import (
	"net"
	"os"
	"syscall"
)

// writeWithCredentials writes a packet with the credentials of the process,
// so that the server can accept a client of the same user without a cookie.
func writeWithCredentials(socket net.Conn, packet []byte) error {
	unixSocket, ok := socket.(*net.UnixConn)
	if !ok {
		_, err := socket.Write(packet)
		return err
	}

	credentials := syscall.UnixCredentials(&syscall.Ucred{
		Pid: int32(os.Getpid()),
		Uid: uint32(os.Getuid()),
		Gid: uint32(os.Getgid()),
	})
	_, _, err := unixSocket.WriteMsgUnix(packet, credentials, nil)
	return err
}
