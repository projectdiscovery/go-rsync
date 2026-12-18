package rsync

import (
	"errors"

	"golang.org/x/crypto/ssh"
)

// TODO: implement the SSH transport. It needs authentication, host key
// verification, the session's stdin and stdout pipes, and server arguments
// built from the module and path.
var errSSHNotImplemented = errors.New("SSH transport is not implemented")

type SSH struct {
	client  *ssh.Client
	session *ssh.Session
}

// NewSSH always returns an error: the SSH transport is not implemented.
func NewSSH(_ string, _ string, _ string, _ string) (*SSH, error) {
	return nil, errSSHNotImplemented
}

func (s *SSH) Write(p []byte) (n int, err error) {
	return s.session.Stdout.Write(p)
}

func (s *SSH) Read(p []byte) (n int, err error) {
	return s.session.Stdin.Read(p)
}

func (s *SSH) Close() error {
	return s.client.Close()
}
