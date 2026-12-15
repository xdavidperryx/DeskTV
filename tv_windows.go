package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/hashicorp/mdns"
	"golang.org/x/sys/windows"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unsafe"
)

func protect(b []byte, encrypt bool) ([]byte, error) {
	if len(b) == 0 {
		return nil, errors.New("Empty pairing data")
	}
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	var err error
	if encrypt {
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, 1, &out)
	} else {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, 1, &out)
	}
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return append([]byte{}, unsafe.Slice(out.Data, int(out.Size))...), nil
}
func storeTV(dir, file string, x any) error {
	b, e := json.Marshal(x)
	if e != nil {
		return e
	}
	if file == "pair.bin" {
		b, e = protect(b, true)
		if e != nil {
			return e
		}
	}
	f, e := os.CreateTemp(dir, "tv-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), filepath.Join(dir, file))
}
func creds(dir string) (id identity, e error) {
	b, e := os.ReadFile(filepath.Join(dir, "pair.bin"))
	if e != nil {
		return id, errors.New("Pair DeskTV with your TV first.")
	}
	b, e = protect(b, false)
	if e != nil {
		return id, e
	}
	e = json.Unmarshal(b, &id)
	return
}

const defaultSequence = "HOME F3 WAIT LEFT LEFT LEFT LEFT LEFT LEFT LEFT LEFT RIGHT RIGHT RIGHT OK"

func prefs(dir string) (o TVPrefs) {
	defer o.migrate()
	o.Sequence = defaultSequence
	b, e := os.ReadFile(filepath.Join(dir, "television.json"))
	if os.IsNotExist(e) {
		o.DelayConfigured = true
	}
	if e == nil {
		if json.Unmarshal(b, &o) != nil {
			return TVPrefs{}
		}
	}
	return
}
func valid(host string) bool {
	ip := net.ParseIP(host)
	return ip.To4() != nil && (ip.IsPrivate() || ip.IsLinkLocalUnicast())
}
func discover() []string {
	entries := make(chan *mdns.ServiceEntry, 64)
	p := mdns.DefaultParams("_androidtvremote2._tcp")
	p.Timeout = 2800 * time.Millisecond
	p.DisableIPv6 = true
	p.Entries = entries
	mdns.Query(p)
	close(entries)
	var list []string
	for item := range entries {
		ip := item.AddrV4.String()
		if !valid(ip) || item.Port != 6466 {
			continue
		}
		name := strings.Split(item.Name, "._androidtvremote2")[0]
		list = append(list, ip+"   "+name)
	}
	sort.Strings(list)
	return list
}
func command(dir string, o TVPrefs, act string) (string, error) {
	if !valid(o.Host) {
		return "", errors.New("Use your TV's local IPv4 address.")
	}
	id, e := creds(dir)
	if e != nil {
		return "", e
	}
	return control(net.JoinHostPort(o.Host, "6466"), id, o, act)
}
func prepareTV(dir string, t TVPrefs, target *Layout) error {
	if t.Wake || t.Input {
		if _, e := command(dir, t, "auto"); e != nil {
			return fmt.Errorf("TV remote command: %w", e)
		}
		trace("TV remote command completed")
		if _, e := command(dir, t, "verify"); e != nil {
			return fmt.Errorf("TV power confirmation: %w", e)
		}
		trace("TV power confirmed")
	}
	return refreshRoutes(target, 41)
}
func refreshRoutes(target *Layout, attempts int) error {
	var e error
	for i := 0; i < attempts; i++ {
		var all Layout
		all, e = inspect(1)
		if e == nil {
			var updated Layout
			updated, e = rebind(*target, all)
			if e == nil {
				for i, p := range updated.Paths {
					if p != target.Paths[i] {
						trace("Rebound Windows display route %d", i+1)
					}
				}
				*target = updated
			}
			if e == nil {
				return nil
			}
		}
		trace("HDMI detection: %v", e)
		if i+1 < attempts {
			time.Sleep(400 * time.Millisecond)
		}
	}
	return fmt.Errorf("Windows display detection: %w", e)
}
