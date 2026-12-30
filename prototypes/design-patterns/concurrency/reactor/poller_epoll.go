//go:build linux

package main

import (
	"syscall"
	"time"
)

// poller is the Linux epoll version of the event demultiplexer.
type poller struct {
	ep     int
	events [128]syscall.EpollEvent
}

func newPoller() (*poller, error) {
	ep, err := syscall.EpollCreate1(0)
	return &poller{ep: ep}, err
}

func (p *poller) add(fd int) error {
	return syscall.EpollCtl(p.ep, syscall.EPOLL_CTL_ADD, fd, &syscall.EpollEvent{Events: syscall.EPOLLIN, Fd: int32(fd)})
}

func (p *poller) wantWrite(fd int, on bool) {
	ev := syscall.EpollEvent{Events: syscall.EPOLLIN, Fd: int32(fd)}
	if on {
		ev.Events |= syscall.EPOLLOUT
	}
	_ = syscall.EpollCtl(p.ep, syscall.EPOLL_CTL_MOD, fd, &ev)
}

func (p *poller) wait(timeout time.Duration) ([]event, error) {
	n, err := syscall.EpollWait(p.ep, p.events[:], int(timeout.Milliseconds()))
	if err == syscall.EINTR {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]event, 0, n)
	for _, e := range p.events[:n] {
		out = append(out, event{
			fd: int(e.Fd),
			// errors and hang-ups surface through read, so treat them as readable
			readable: e.Events&(syscall.EPOLLIN|syscall.EPOLLERR|syscall.EPOLLHUP) != 0,
			writable: e.Events&syscall.EPOLLOUT != 0,
		})
	}
	return out, nil
}

func (p *poller) close() { syscall.Close(p.ep) }
