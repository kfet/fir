package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ErrSessionBusy reports that another process holds a session's lock.
var ErrSessionBusy = errors.New("session is active in another process")

// SetUserSessionNameInFile records a user- or client-chosen (locked) name
// in a stored transcript that no SessionStore in this process has open. It
// takes the session's lock for the write and never forks: a transcript in a
// read-only store, or one another process holds, is refused.
func SetUserSessionNameInFile(path, name string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if _, err := os.Stat(abs); err != nil {
		return err
	}
	if ro, ok := ReadOnlyStoreFor(abs); ok {
		return fmt.Errorf("session is in read-only session store %q", ro.Label)
	}
	lock, ok := tryLockSession(abs)
	if !ok {
		return ErrSessionBusy
	}
	ss := &SessionStore{
		sessionDir: filepath.Dir(abs),
		persist:    true,
		byID:       make(map[string]*SessionEntry),
		labelsById: make(map[string]string),
		lock:       lock,
	}
	ss.mu.Lock()
	ss.loadFile(abs)
	ss.mu.Unlock()
	defer ss.Close()
	ss.AppendUserSessionInfo(name)
	return nil
}
