//go:build !windows

package agy

import (
	"errors"
	"net"
)

func tracePipe() (string, net.Listener, error) {
	return "", nil, errors.New("managed Antigravity profiles require Windows")
}
