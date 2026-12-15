package main

import (
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
)

// Some Android TV Remote Service devices advertise a wake listener on
// 6465. It receives no data. All remote commands still require pinned TLS.
func prime(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || port != "6466" || !net.ParseIP(host).IsPrivate() {
		return "unavailable"
	}
	c, err := net.DialTimeout("tcp4", net.JoinHostPort(host, "6465"), 1200*time.Millisecond)
	if err != nil {
		return "no reply"
	}
	c.Close()
	return "answered"
}
func terminal(e error) bool {
	return e != nil && (strings.Contains(e.Error(), "identity changed") || strings.Contains(e.Error(), "certificate") || strings.Contains(e.Error(), "Pair again") || strings.Contains(e.Error(), "did not offer"))
}
func openFor(addr string, id identity, action string, wake bool) (*link, error) {
	return firstAttempt(addr, id, action, wake, prime, openRemote)
}
func firstAttempt(addr string, id identity, action string, wake bool, knock func(string) string, open func(string, identity) (*link, error)) (*link, error) {
	resultCh := make(chan string, 1)
	if wake {
		go func() { resultCh <- knock(addr) }()
	}
	l, e := open(addr, id)
	if e == nil || terminal(e) {
		return l, e
	}
	if !wake && action != "verify" {
		return nil, fmt.Errorf("Remote connection: %w", e)
	}
	first := e
	result := "not requested"
	if wake {
		select {
		case result = <-resultCh:
		default:
			result = "started"
		}
	}
	attempts := 2
	if wake {
		attempts = 4
	}
	until := time.Now().Add(14 * time.Second)
	for i := 0; i < attempts && time.Now().Before(until); i++ {
		if i > 0 || !wake {
			time.Sleep(time.Duration(i+1) * 350 * time.Millisecond)
		}
		l, e = open(addr, id)
		if e == nil || terminal(e) {
			return l, e
		}
	}
	return nil, fmt.Errorf("TV connection failed before power confirmation.\nFirst attempt: %v\nNetwork wake listener: %s.\nLast attempt: %w", first, result, e)
}

// Read unsolicited power changes over the existing TLS connection. A read
// timeout discards this stream because it may have ended partway through a frame.
func (l *link) watchOn(d time.Duration) error {
	until := time.Now().Add(d)
	l.SetDeadline(until)
	defer func() { l.SetDeadline(time.Now().Add(7 * time.Second)) }()
	for time.Now().Before(until) {
		f, e := l.recv()
		if e != nil {
			return e
		}
		if f.has(8) {
			if e = l.send(field(9, num(1, parse(f[8]).val(1)))); e != nil {
				return e
			}
		}
		if f.has(3) {
			return errors.New("TV rejected the command")
		}
		if f.has(40) && parse(f[40]).val(1) == 1 {
			l.on = true
			return nil
		}
	}
	return errors.New("No power update")
}

// Take ownership of the connection. Use a one-way wake request first.
// A single legacy toggle is permitted only after a fresh standby report.
func wakeTV(l *link, addr string, id identity) (*link, error) {
	if l.on {
		return l, nil
	}
	if e := l.key(224); e != nil {
		l.Close()
		return nil, fmt.Errorf("Sending WAKEUP: %w", e)
	}
	start := time.Now()
	last := l.watchOn(4 * time.Second)
	if last == nil {
		return l, nil
	}
	l.Close()
	toggled, primed, retried := false, false, false
	for time.Since(start) < 23*time.Second {
		time.Sleep(650 * time.Millisecond)
		next, e := openRemote(addr, id)
		if e != nil {
			if terminal(e) {
				return nil, e
			}
			last = e
			if !primed {
				prime(addr)
				primed = true
			}
			continue
		}
		if next.on {
			return next, nil
		}
		if toggled && !retried {
			// A later connection still reports standby. Retry only the wake-only key.
			retried = true
			go prime(addr)
			if e = next.key(224); e != nil {
				next.Close()
				last = e
				continue
			}
		} else if !toggled && time.Since(start) >= 4*time.Second {
			// Allow a delayed initial state update before resorting to a toggle.
			toggled = true
			if e = next.key(26); e != nil {
				next.Close()
				return nil, fmt.Errorf("Sending POWER: %w", e)
			}
		}
		e = next.watchOn(3500 * time.Millisecond)
		if e == nil {
			return next, nil
		}
		next.Close()
		last = errors.New("TV connected but still reported standby")
	}
	return nil, fmt.Errorf("Wake unconfirmed. WAKEUP sent, fallback POWER sent: %t, WAKEUP retried: %t.\nLast status: %w", toggled, retried, last)
}
