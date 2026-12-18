package main

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"syscall"
	"time"

	"github.com/Takizawa747/MyriS/backend/internal/config"
)

// socketMode lets the service user and its group connect to the unix socket.
// The reverse proxy gets access by being in that group.
const socketMode = 0o660

// listen opens the listener for l. config.Load has already made sure that a
// TCP address is a loopback address.
func listen(l config.Listen) (net.Listener, error) {
	if l.Network == "unix" {
		return listenUnix(l.Address)
	}
	return net.Listen(l.Network, l.Address)
}

// listenUnix creates a unix socket at path with mode 0660. A stale socket
// left behind by a process that is gone is replaced; any other file at path
// is left alone and reported. Closing the listener removes the socket.
func listenUnix(path string) (net.Listener, error) {
	if err := removeStaleSocket(path); err != nil {
		return nil, err
	}
	// bind(2) creates the socket file with mode 0777 minus the umask. Narrow
	// the umask while binding so that the socket is never more open than
	// socketMode, then set the mode exactly.
	oldMask := syscall.Umask(0o777 &^ socketMode)
	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	syscall.Umask(oldMask)
	if err != nil {
		return nil, err
	}
	ln.SetUnlinkOnClose(true)
	if err := os.Chmod(path, socketMode); err != nil {
		ln.Close()
		return nil, err
	}
	return ln, nil
}

// removeStaleSocket removes the socket at path if no process accepts
// connections on it any more.
func removeStaleSocket(path string) error {
	fi, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if fi.Mode().Type() != fs.ModeSocket {
		return fmt.Errorf("%s exists and is not a socket; not removing it", path)
	}
	c, err := net.DialTimeout("unix", path, time.Second)
	switch {
	case err == nil:
		c.Close()
		return fmt.Errorf("%s is in use by another process", path)
	case errors.Is(err, syscall.ECONNREFUSED):
		return os.Remove(path) // nobody listens: left over from a crash
	default:
		return fmt.Errorf("check existing socket %s: %w", path, err)
	}
}
