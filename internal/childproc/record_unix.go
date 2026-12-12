//go:build !windows

package childproc

import (
	"errors"
	"time"
)

// startTime is when pid started, or errNoProcess if it does not exist. Tests
// replace it to make a lookup fail.
var startTime = processStart

// ownerAlive reports whether pid may still be the process started at start.
// An owner that cannot be looked up counts as alive, so its groups are
// left for a later start.
func ownerAlive(pid int, start string) bool {
	s, err := startTime(pid)
	if err != nil {
		return !errors.Is(err, errNoProcess)
	}
	return s == start
}

// endGroup terminates the group led by pid unless pid now names a process
// started at another time, and reports whether the record is done with. A
// group whose leader has exited keeps its ID, and no new process can take
// that ID while the group lives. When pid cannot be looked up, nothing is
// signalled and the record is kept for a later start.
func endGroup(pid int, start string, grace time.Duration) bool {
	s, err := startTime(pid)
	switch {
	case err == nil && s != start:
		return true
	case err != nil && !errors.Is(err, errNoProcess):
		return false
	}
	stop(pid, grace)
	return true
}
