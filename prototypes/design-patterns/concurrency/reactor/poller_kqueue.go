//go:build darwin || freebsd || netbsd || openbsd

package main

import (
	"syscall"
	"time"
)

// poller is the "synchronous event demultiplexer": one blocking call that
// says which of many sockets are ready. This is the BSD/macOS kqueue version.
type poller struct {
	kq     int
	events [128]syscall.Kevent_t
}

func newPoller() (*poller, error) {
	kq, err := syscall.Kqueue()
	return &poller{kq: kq}, err
}

func (p *poller) change(fd int, filter, flags int) error {
	var ev syscall.Kevent_t
	syscall.SetKevent(&ev, fd, filter, flags)
	_, err := syscall.Kevent(p.kq, []syscall.Kevent_t{ev}, nil, nil)
	return err
}

func (p *poller) add(fd int) error { return p.change(fd, syscall.EVFILT_READ, syscall.EV_ADD) }

// wantWrite toggles "tell me when the send buffer has room again".
func (p *poller) wantWrite(fd int, on bool) {
	flag := syscall.EV_DELETE
	if on {
		flag = syscall.EV_ADD
	}
	_ = p.change(fd, syscall.EVFILT_WRITE, flag) // deleting an absent filter is harmless
}

func (p *poller) wait(timeout time.Duration) ([]event, error) {
	ts := syscall.NsecToTimespec(timeout.Nanoseconds())
	n, err := syscall.Kevent(p.kq, nil, p.events[:], &ts)
	if err == syscall.EINTR {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]event, 0, n)
	for _, e := range p.events[:n] {
		out = append(out, event{
			fd:       int(e.Ident),
			readable: e.Filter == syscall.EVFILT_READ,
			writable: e.Filter == syscall.EVFILT_WRITE,
		})
	}
	return out, nil
}

// close releases the kqueue. Closing a socket removes its filters.
func (p *poller) close() { syscall.Close(p.kq) }
