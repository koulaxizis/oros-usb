package main

import (
	"os"
	"path/filepath"
	"strings"
)

// Smart cards and signature tokens (K4, gap list 10): pcscd talks to the
// card reader, OpenSC knows the cards (Greek and other national ID cards
// with certificates, PIV, IDPrime, many qualified signature tokens), and
// p11-kit's proxy hands every PKCS#11 module the system has to Chromium,
// so a site that asks for a certificate (banks, public services) offers
// the card's and Chromium asks for its PIN. "oros-system smartcard
// --session" registers the proxy in the orOS user's NSS database at each
// start (the home folder keeps it; this repairs it after a reset); the
// System panel lists readers and whether a card is in.

// p11Proxy is p11-kit's PKCS#11 proxy module.
var p11Proxy = "/usr/lib/x86_64-linux-gnu/p11-kit-proxy.so"

const p11Name = "orOS smart cards (p11-kit)"

// nssDir is Chromium's certificate database for this user.
func nssDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".pki", "nssdb")
}

// smartcardSession registers the proxy once; quiet when it is there.
func smartcardSession() int {
	if _, err := os.Stat(p11Proxy); err != nil {
		return 0 // an image without smart card support
	}
	dir := nssDir()
	db := "sql:" + dir
	if _, err := os.Stat(filepath.Join(dir, "cert9.db")); err != nil {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			logf("smartcard: %v", err)
			return 1
		}
		if out, err := run("certutil", "-N", "-d", db, "--empty-password"); err != nil {
			logf("smartcard: certutil: %s", strings.TrimSpace(out))
			return 1
		}
	}
	out, err := run("modutil", "-dbdir", db, "-list")
	if err == nil && strings.Contains(out, p11Proxy) {
		return 0
	}
	if out, err := run("modutil", "-dbdir", db, "-force", "-add", p11Name, "-libfile", p11Proxy); err != nil {
		logf("smartcard: modutil: %s", strings.TrimSpace(out))
		return 1
	}
	return 0
}

type cardReader struct {
	Name string `json:"name"`
	Card bool   `json:"card"`
}

// parseReaders reads "opensc-tool --list-readers":
//
//	# Detected readers (pcsc)
//	Nr.  Card  Features  Name
//	0    Yes             Alcor Micro AU9540 00 00
func parseReaders(out string) []cardReader {
	rs := []cardReader{}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 3 || !digits(f[0]) {
			continue
		}
		card := strings.EqualFold(f[1], "yes")
		if !card && !strings.EqualFold(f[1], "no") {
			continue
		}
		rest := f[2:]
		if len(rest) > 2 && rest[0] == "PIN" && rest[1] == "pad" {
			rest = rest[2:] // the Features column
		}
		rs = append(rs, cardReader{Name: strings.Join(rest, " "), Card: card})
	}
	return rs
}

// smartcardList is "smartcard.list": the readers, hidden in the panel
// when there are none.
func smartcardList() reply {
	// Without a reader opensc-tool says so and fails: that is an empty
	// list, not an error.
	out, _ := run("opensc-tool", "--list-readers")
	return reply{"ok": true, "readers": parseReaders(out)}
}
