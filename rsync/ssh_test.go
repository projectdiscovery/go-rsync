package rsync

import (
	"errors"
	"testing"
)

func TestSSHNotImplemented(t *testing.T) {
	const addr = "127.0.0.1:22"

	if _, err := NewSSH(addr, "user", "password", "rsync --server"); !errors.Is(err, errSSHNotImplemented) {
		t.Errorf("NewSSH() error = %v, want %v", err, errSSHNotImplemented)
	}
	if _, err := SSHClient(nil, addr, "module", ".", nil); !errors.Is(err, errSSHNotImplemented) {
		t.Errorf("SSHClient() error = %v, want %v", err, errSSHNotImplemented)
	}
}
