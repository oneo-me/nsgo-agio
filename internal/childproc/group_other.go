//go:build !windows && !linux

package childproc

import "syscall"

// waitExit blocks until the child pid has exited, leaving it unreaped.
func waitExit(pid int) error {
	kq, err := syscall.Kqueue()
	if err != nil {
		return err
	}
	defer syscall.Close(kq)
	change := make([]syscall.Kevent_t, 1)
	syscall.SetKevent(&change[0], pid, syscall.EVFILT_PROC, syscall.EV_ADD|syscall.EV_ONESHOT)
	change[0].Fflags = syscall.NOTE_EXIT
	event := make([]syscall.Kevent_t, 1)
	for {
		n, err := syscall.Kevent(kq, change, event, nil)
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			return err
		}
		if n == 0 {
			continue
		}
		// A child that has already exited is a zombie, which cannot be
		// watched; only Wait reaps it, so it is still there.
		if event[0].Flags&syscall.EV_ERROR != 0 && syscall.Errno(event[0].Data) != syscall.ESRCH {
			return syscall.Errno(event[0].Data)
		}
		return nil
	}
}

// groupLive reports whether group pgid has a member that is not a zombie.
// macOS refuses to signal a group of zombies; where a zombie leader does
// count, it only makes stop wait for the kill.
func groupLive(pgid int) bool {
	return syscall.Kill(-pgid, 0) == nil
}
