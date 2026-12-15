package main

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"strings"
	"time"
)

// Android TV Remote v2: length-prefixed protobuf frames over mutual TLS.
// Field numbers follow polo.proto and remotemessage.proto in androidtvremote2.
func num(n, v int) []byte {
	return binary.AppendUvarint(binary.AppendUvarint(nil, uint64(n<<3)), uint64(v))
}
func cat(parts ...[]byte) []byte { return bytes.Join(parts, nil) }
func field(n int, b ...[]byte) []byte {
	x := cat(b...)
	return append(binary.AppendUvarint(binary.AppendUvarint(nil, uint64(n<<3|2)), uint64(len(x))), x...)
}

type fields map[int][]byte

func parse(b []byte) fields {
	f := fields{}
	for len(b) > 0 {
		t, n := binary.Uvarint(b)
		if n <= 0 || t < 8 {
			return nil
		}
		b = b[n:]
		k := int(t >> 3)
		switch t & 7 {
		case 0:
			_, n = binary.Uvarint(b)
			if n <= 0 {
				return nil
			}
			f[k] = b[:n]
			b = b[n:]
		case 2:
			l, m := binary.Uvarint(b)
			if m <= 0 || l > uint64(len(b)-m) {
				return nil
			}
			b = b[m:]
			f[k] = b[:l]
			b = b[l:]
		case 1:
			if len(b) < 8 {
				return nil
			}
			b = b[8:]
		case 5:
			if len(b) < 4 {
				return nil
			}
			b = b[4:]
		default:
			return nil
		}
	}
	return f
}
func (f fields) val(i int) int  { v, _ := binary.Uvarint(f[i]); return int(v) }
func (f fields) has(i int) bool { _, ok := f[i]; return ok }

type identity struct{ Cert, Key, Pin []byte }

func fresh() (identity, error) {
	k, e := rsa.GenerateKey(rand.Reader, 2048)
	if e != nil {
		return identity{}, e
	}
	serial, e := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	if e != nil {
		return identity{}, e
	}
	t := &x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: "DeskTV"}, NotBefore: time.Now().Add(-24 * time.Hour), NotAfter: time.Now().AddDate(10, 0, 0), KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment}
	b, e := x509.CreateCertificate(rand.Reader, t, t, &k.PublicKey, k)
	return identity{b, x509.MarshalPKCS1PrivateKey(k), nil}, e
}

type link struct {
	*tls.Conn
	in       *bufio.Reader
	on       bool
	appLinks bool
}

func connect(addr string, id identity, pair bool) (*link, error) {
	k, e := x509.ParsePKCS1PrivateKey(id.Key)
	if e != nil {
		return nil, e
	}
	cfg := &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: true, // self-signed TV, PIN authenticated at pairing and pinned thereafter
		GetClientCertificate: func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
			return &tls.Certificate{Certificate: [][]byte{id.Cert}, PrivateKey: k}, nil
		},
		VerifyConnection: func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 {
				return errors.New("Missing TV certificate")
			}
			if !pair && !bytes.Equal(cs.PeerCertificates[0].RawSubjectPublicKeyInfo, id.Pin) {
				return errors.New("TV identity changed. Verify the address and pair again.")
			}
			return nil
		}}
	c, e := tls.DialWithDialer(&net.Dialer{Timeout: 4 * time.Second}, "tcp", addr, cfg)
	if e != nil {
		return nil, e
	}
	c.SetDeadline(time.Now().Add(7 * time.Second))
	return &link{c, bufio.NewReader(c), false, false}, nil
}
func (l *link) send(b []byte) error {
	_, e := l.Write(append(binary.AppendUvarint(nil, uint64(len(b))), b...))
	return e
}
func (l *link) recv() (fields, error) {
	n, e := binary.ReadUvarint(l.in)
	if e != nil {
		return nil, e
	}
	if n == 0 || n > 1024*1024 {
		return nil, errors.New("Invalid remote message size")
	}
	b := make([]byte, n)
	if _, e = io.ReadFull(l.in, b); e != nil {
		return nil, e
	}
	f := parse(b)
	if f == nil {
		return nil, errors.New("Invalid remote message")
	}
	return f, nil
}
func (l *link) exchange(tag, expect int, payload []byte) error {
	if e := l.send(cat(num(1, 2), num(2, 200), field(tag, payload))); e != nil {
		return e
	}
	f, e := l.recv()
	if e != nil {
		return e
	}
	if f.val(2) != 200 || !f.has(expect) {
		return fmt.Errorf("Pairing rejected (step %d, status %d). Start pairing again.", tag, f.val(2))
	}
	return nil
}
func pairing(addr string, ask func() string) (identity, error) {
	id, e := fresh()
	if e != nil {
		return id, e
	}
	l, e := connect(addr, id, true)
	if e != nil {
		return id, e
	}
	defer l.Close()
	enc := field(1, num(1, 3), num(2, 6))
	if e = l.exchange(10, 11, cat(field(1, []byte("atvremote")), field(2, []byte("DeskTV")))); e != nil {
		return id, e
	}
	if e = l.exchange(20, 20, cat(enc, num(3, 1))); e != nil {
		return id, e
	}
	if e = l.exchange(30, 31, cat(enc, num(2, 1))); e != nil {
		return id, e
	}
	code, e := hex.DecodeString(strings.TrimSpace(ask()))
	if e != nil || len(code) != 3 {
		return id, errors.New("Enter all six characters from the TV. Click Pair to retry.")
	}
	server := l.ConnectionState().PeerCertificates[0]
	client, e := x509.ParseCertificate(id.Cert)
	if e != nil {
		return id, e
	}
	h := sha256.New()
	for _, cert := range []*x509.Certificate{client, server} {
		pub, ok := cert.PublicKey.(*rsa.PublicKey)
		if !ok {
			return id, errors.New("Unsupported pairing certificate")
		}
		h.Write(pub.N.Bytes())
		h.Write(big.NewInt(int64(pub.E)).Bytes())
	}
	h.Write(code[1:])
	secret := h.Sum(nil)
	if secret[0] != code[0] {
		return id, errors.New("Code mismatch. Click Pair and use the new code.")
	}
	l.SetDeadline(time.Now().Add(7 * time.Second))
	if e = l.exchange(40, 41, field(1, secret)); e != nil {
		return id, e
	}
	id.Pin = server.RawSubjectPublicKeyInfo
	return id, nil
}
func (l *link) start() error {
	active := 35 | 512
	for {
		f, e := l.recv()
		if e != nil {
			return e
		}
		switch {
		case f.has(1):
			active &= parse(f[1]).val(1)
			l.appLinks = active&512 != 0
			if active&34 != 34 {
				return errors.New("TV did not offer power and key control")
			}
			e = l.send(field(1, num(1, active), field(2, num(3, 1), field(4, []byte("1")), field(5, []byte("atvremote")), field(6, []byte("1.0.0")))))
		case f.has(2):
			e = l.send(field(2, num(1, active)))
		case f.has(3):
			return errors.New("Remote request rejected. Pair again.")
		case f.has(8):
			e = l.send(field(9, num(1, parse(f[8]).val(1))))
		case f.has(40):
			l.on = parse(f[40]).val(1) != 0
			return nil
		}
		if e != nil {
			return e
		}
	}
}
func (l *link) key(k int) error { return l.send(field(10, num(1, k), num(2, 3))) }
func openRemote(addr string, id identity) (*link, error) {
	l, e := connect(addr, id, false)
	if e != nil {
		return nil, fmt.Errorf("TCP/TLS connection to %s: %w", addr, e)
	}
	if e = l.start(); e != nil {
		l.Close()
		return nil, fmt.Errorf("Remote handshake and power report: %w", e)
	}
	return l, nil
}

const tclHDMI1 = "content://android.media.tv/passthrough/com.tcl.tvinput%2F.TvPassThroughService%2FHW15"

type TVPrefs struct {
	LegacyKey          bool
	DelayConfigured    bool
	Host               string
	Wake, Input, Sleep bool
	Menu               bool
	Delay              int
	Sequence           string
}

func (o *TVPrefs) migrate() {
	if !o.DelayConfigured {
		o.Delay = 0
		o.Menu = true
	}
	o.DelayConfigured = true
}
func directInput(o TVPrefs, action string) bool {
	return action == "direct" || action == "auto" && !o.Menu
}
func sequence(s string) ([]int, error) {
	m := map[string]int{"HOME": 3, "F3": 133, "INPUT": 178, "LEFT": 21, "RIGHT": 22, "UP": 19, "DOWN": 20, "OK": 23, "ENTER": 66, "BACK": 4, "WAIT": 0}
	var keys []int
	for _, name := range strings.Fields(strings.ToUpper(strings.ReplaceAll(s, ",", " "))) {
		k, ok := m[name]
		if !ok {
			return nil, fmt.Errorf("Unknown navigation key %q", name)
		}
		keys = append(keys, k)
	}
	if len(keys) == 0 || len(keys) > 32 {
		return nil, errors.New("Use 1 to 32 navigation keys")
	}
	return keys, nil
}
func control(addr string, id identity, o TVPrefs, action string) (string, error) {
	canWake := action == "wake" || action == "auto" && o.Wake
	l, e := openFor(addr, id, action, canWake)
	if e != nil {
		return "", e
	}
	defer func() {
		if l != nil {
			l.Close()
		}
	}()
	if action == "check" {
		if l.on {
			return "Connected. TV reports on.", nil
		}
		return "Connected. TV reports standby.", nil
	}
	if action == "sleep" {
		if !l.on {
			return "TV is already in standby.", nil
		}
		if e = l.key(26); e != nil {
			return "", e
		}
		time.Sleep(400 * time.Millisecond)
		return "Standby sent. Check the screen.", nil
	}
	if !l.on {
		if !canWake {
			return "", errors.New("TV reported standby. No wake command was requested.")
		}
		l, e = wakeTV(l, addr, id)
		if e != nil {
			return "", e
		}
	}
	if action == "verify" {
		return "Ready", nil
	}
	if action == "wake" {
		return "TV reports on.", nil
	}
	if action == "auto" && o.Input && o.Delay > 0 {
		l.Close()
		time.Sleep(time.Duration(min(30, o.Delay)) * time.Second)
		l, e = openFor(addr, id, "verify", false)
		if e != nil {
			return "", e
		}
		if !l.on {
			return "", errors.New("TV entered standby during startup")
		}
	}
	if action == "auto" && !o.Input {
		return "TV ready.", nil
	}
	if directInput(o, action) && !o.LegacyKey {
		if !l.appLinks {
			return "", errors.New("TV does not advertise app links. Try Menu keys.")
		}
		if e = l.send(field(90, field(1, []byte(tclHDMI1)))); e != nil {
			return "", e
		}
		return "TCL input link sent. Check the TV for HDMI 1.", nil
	}
	keys := []int{243}
	if action == "menu" || action == "auto" && o.Menu {
		keys, e = sequence(o.Sequence)
		if e != nil {
			return "", e
		}
	}
	l.SetDeadline(time.Now().Add(45 * time.Second))
	for _, k := range keys {
		if k != 0 {
			if e = l.key(k); e != nil {
				return "", e
			}
		}
		switch k {
		case 0, 3, 133, 178:
			time.Sleep(750 * time.Millisecond)
		default:
			time.Sleep(165 * time.Millisecond)
		}
	}
	return "Keys sent. Check that HDMI 1 is visible on the TV.", nil
}
