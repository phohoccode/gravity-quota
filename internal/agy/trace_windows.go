package agy

import (
	"crypto/rand"
	"fmt"
	"net"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

func tracePipe() (string, net.Listener, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", nil, err
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", nil, err
	}
	path := fmt.Sprintf(`\\.\pipe\gravityquota-%x`, nonce)
	sddl := fmt.Sprintf("D:P(A;;GA;;;%s)(A;;GA;;;SY)", user.User.Sid)
	listener, err := winio.ListenPipe(path, &winio.PipeConfig{SecurityDescriptor: sddl})
	return path, listener, err
}
