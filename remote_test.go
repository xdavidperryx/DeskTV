package main

import (
	"bufio"
	"bytes"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"reflect"
	"testing"
	"time"
)

func TestRemote(t *testing.T) {
	for _, scenario := range []string{"normal", "disconnect", "fallback", "retry"} {
		t.Run(scenario, func(t *testing.T) { t.Parallel(); simulate(t, scenario) })
	}
}
func simulate(t *testing.T, scenario string) {
	srv, err := fresh()
	if err != nil {
		t.Fatal(err)
	}
	sk, _ := x509.ParsePKCS1PrivateKey(srv.Key)
	ln, e := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{srv.Cert}, PrivateKey: sk}}, ClientAuth: tls.RequireAnyClientCert})
	if e != nil {
		t.Fatal(e)
	}
	defer ln.Close()
	addr := ln.Addr().String()
	codes := make(chan string, 1)
	done := make(chan error, 1)
	go func() {
		defer func() {
			if x := recover(); x != nil {
				done <- fmt.Errorf("%v", x)
			}
		}()
		must := func(e error) {
			if e != nil {
				panic(e)
			}
		}
		verify := func(ok bool) {
			if !ok {
				panic("unexpected wire data")
			}
		}
		on := false
		plan := [][]int{nil, {224, 900}, {}, {}, {21, 22, 23}, {26}, {}}
		if scenario == "fallback" {
			plan = append([][]int{nil, {224}, {26, 900}}, plan[2:]...)
		}
		if scenario == "retry" {
			plan = append([][]int{nil, {224}, {26}, {224, 900}}, plan[2:]...)
		}
		if scenario == "disconnect" {
			plan = append([][]int{nil, {}, {224, 900}}, plan[2:]...)
		}
		for step, want := range plan {
			c, e := ln.Accept()
			must(e)
			c.SetDeadline(time.Now().Add(6 * time.Second))
			l := &link{c.(*tls.Conn), bufio.NewReader(c), false, false}
			next := func() fields { f, e := l.recv(); must(e); return f }
			if step == 0 {
				for _, v := range [][2]int{{10, 11}, {20, 20}, {30, 31}} {
					f := next()
					verify(f.val(2) == 200 && f.val(1) == 2 && f.has(v[0]))
					if v[0] == 10 {
						verify(string(parse(f[10])[1]) == "atvremote")
					}
					must(l.send(cat(num(1, 2), num(2, 200), field(v[1]))))
				}
				pk := l.ConnectionState().PeerCertificates[0].PublicKey.(*rsa.PublicKey)
				sum := sha256.Sum256(bytes.Join([][]byte{pk.N.Bytes(), {1, 0, 1}, sk.N.Bytes(), {1, 0, 1, 0xab, 0xcd}}, nil))
				codes <- fmt.Sprintf("%02xABCD", sum[0])
				verify(bytes.Equal(parse(next()[40])[1], sum[:]))
				must(l.send(cat(num(1, 2), num(2, 200), field(41, field(1, sum[:])))))
				l.Close()
				continue
			}
			if scenario == "disconnect" && step == 1 {
				l.Close()
				continue
			}
			must(l.send(field(1, num(1, 639), field(2, bytes.Repeat([]byte{1}, 180)))))
			verify(parse(next()[1]).val(1) == 547)
			must(l.send(field(2, num(1, 639))))
			verify(parse(next()[2]).val(1) == 547)
			must(l.send(field(8, num(1, 73))))
			verify(parse(next()[9]).val(1) == 73)
			state := field(40)
			if on {
				state = field(40, num(1, 1))
			}
			must(l.send(state))
			for _, k := range want {
				if k == 900 {
					req := next()
					verify(string(parse(req[90])[1]) == "content://android.media.tv/passthrough/com.tcl.tvinput%2F.TvPassThroughService%2FHW15")
					continue
				}
				f := parse(next()[10])
				verify(f.val(1) == k && f.val(2) == 3)
				if scenario == "retry" && step <= 2 {
					continue
				}
				if k == 224 && scenario == "fallback" {
					continue
				}
				if k == 224 {
					on = true
					must(l.send(field(8, num(1, 24))))
					verify(parse(next()[9]).val(1) == 24)
					must(l.send(field(40, num(1, 1))))
				}
				if k == 26 {
					on = !on
					if on {
						must(l.send(field(40, num(1, 1))))
					}
				}
			}
			if _, e := l.recv(); e == nil {
				panic("extra command")
			}
			l.Close()
		}
		done <- nil
	}()
	id, e := pairing(addr, func() string {
		select {
		case c := <-codes:
			return c
		case <-time.After(5 * time.Second):
			return ""
		}
	})
	if e != nil {
		t.Fatal(e)
	}
	for _, action := range []string{"auto", "verify", "wake", "menu", "sleep", "sleep"} {
		_, e = control(addr, id, TVPrefs{Wake: true, Input: true, Sequence: "LEFT RIGHT OK"}, action)
		if e != nil {
			t.Fatal(action, e)
		}
	}
	if e = <-done; e != nil {
		t.Fatal(e)
	}
}
func TestNavigation(t *testing.T) {
	keys, e := sequence("Home F3, wait left RIGHT OK")
	if e != nil || !reflect.DeepEqual(keys, []int{3, 133, 0, 21, 22, 23}) {
		t.Fatal(keys, e)
	}
	for _, s := range []string{"", "POWER", "unknown"} {
		if _, e := sequence(s); e == nil {
			t.Fatal(s)
		}
	}
	if !bytes.Equal(field(10, num(1, 243), num(2, 3)), []byte{82, 5, 8, 243, 1, 16, 3}) {
		t.Fatal("HDMI packet")
	}
}
func TestToggleEdges(t *testing.T) {
	for _, h := range []int{22, 28, 33, 44} {
		for _, on := range []bool{false, true} {
			pix := togglePixels(h*2, h, on, 0xffffff, 0x111111, 0x888888)
			aa := 0
			for j, p := range pix {
				if p != pix[(h-1-j/(2*h))*h*2+j%(h*2)] {
					t.Fatal("asymmetric raster", h, j)
				}
				if p != 0xffffff && p != 0x111111 && p != 0x888888 {
					aa++
				}
			}
			if aa < 2*h {
				t.Fatal("insufficient smoothing")
			}
		}
	}
}

func TestWakeConcurrent(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	defer close(release)
	knock := func(string) string { close(started); <-release; return "answered" }
	dial := func(string, identity) (*link, error) {
		select {
		case <-started:
			return &link{}, nil
		case <-time.After(time.Second):
			return nil, fmt.Errorf("listener not started")
		}
	}
	if _, e := firstAttempt("", identity{}, "wake", true, knock, dial); e != nil {
		t.Fatal(e)
	}
}
func TestDelayMigration(t *testing.T) {
	p := TVPrefs{Delay: 3, Wake: true, Host: "saved"}
	p.migrate()
	if !p.Menu || p.Delay != 0 || !p.Wake || p.Host != "saved" {
		t.Fatal(p)
	}
	p.Delay = 5
	p.migrate()
	if p.Delay != 5 {
		t.Fatal(p)
	}
}
