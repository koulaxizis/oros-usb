package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPhonesFromSysfs(t *testing.T) {
	root := t.TempDir()
	old := usbSysfs
	usbSysfs = root
	defer func() { usbSysfs = old }()
	put := func(dir string, kv map[string]string) {
		d := filepath.Join(root, dir)
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		for k, v := range kv {
			if err := os.WriteFile(filepath.Join(d, k), []byte(v+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	// A phone with File transfer on, a keyboard, and a phone only charging.
	put("1-2", map[string]string{"busnum": "1", "devnum": "7", "manufacturer": "Google", "product": "Pixel 8", "serial": "35121FDH2000AB"})
	put("1-2:1.0", map[string]string{"interface": "MTP", "bInterfaceClass": "ff"})
	put("1-3", map[string]string{"busnum": "1", "devnum": "8", "product": "Keyboard"})
	put("1-3:1.0", map[string]string{"bInterfaceClass": "03"})
	put("2-1.4", map[string]string{"busnum": "2", "devnum": "3", "manufacturer": "SAMSUNG", "product": "SAMSUNG_Android"})
	put("2-1.4:1.0", map[string]string{"bInterfaceClass": "ff"})
	put("usb1", map[string]string{"busnum": "1"})
	ps := findPhones()
	if len(ps) != 1 || ps[0].Port != "1-2" || ps[0].Bus != "1" || ps[0].Dev != "7" {
		t.Fatalf("%+v", ps)
	}
	if d := phoneDir(ps[0]); d != filepath.Join(mediaRoot, "Pixel_8_00AB") {
		t.Fatalf("dir %s", d)
	}
	vs := phoneVolumes()
	if len(vs) != 1 || vs[0].Path != "mtp:1-2" || !vs[0].Phone || vs[0].FSType != "mtp" || vs[0].Mount != "" {
		t.Fatalf("%+v", vs)
	}
	if _, err := phoneByPath("mtp:1-3"); err == nil {
		t.Fatal("a keyboard is no phone")
	}
	for _, bad := range []string{"1-2/../x", "usb1", "1-2;x", ""} {
		if validPort(bad) {
			t.Fatalf("port %q", bad)
		}
	}
	if phoneName(phone{Maker: "Xiaomi", Product: "MTP"}) != "Xiaomi phone" {
		t.Fatal("name")
	}
}

func TestReadersList(t *testing.T) {
	out := "# Detected readers (pcsc)\nNr.  Card  Features  Name\n0    Yes             Alcor Micro AU9540 00 00\n1    No    PIN pad   REINER SCT cyberJack RFID 01 00\n"
	rs := parseReaders(out)
	if len(rs) != 2 || !rs[0].Card || rs[0].Name != "Alcor Micro AU9540 00 00" || rs[1].Card || rs[1].Name != "REINER SCT cyberJack RFID 01 00" {
		t.Fatalf("%+v", rs)
	}
	if len(parseReaders("No smart card readers found.\n")) != 0 {
		t.Fatal("none")
	}
}

func TestFirmwareUpdatesList(t *testing.T) {
	id1 := "1111111111111111111111111111111111111111"
	id2 := "2222222222222222222222222222222222222222"
	out := `WARNING: something
{"Devices":[
 {"Name":"System Firmware","DeviceId":"` + id1 + `","Version":"1.2","Plugin":"uefi_capsule","Flags":["internal","updatable","needs-reboot"],"Releases":[{"Version":"1.3","Summary":"Firmware for the laptop","Urgency":"high"}]},
 {"Name":"USB-C Dock","DeviceId":"` + id2 + `","Version":"0.9","Plugin":"vli","Flags":["updatable"],"Releases":[{"Version":"1.0","Summary":"Dock firmware"}]},
 {"Name":"Odd","DeviceId":"x; rm","Releases":[{"Version":"1"}]},
 {"Name":"Nothing new","DeviceId":"` + id2 + `","Releases":[]}
]}`
	devs, err := parseFwUpdates(out, false)
	if err != nil || len(devs) != 2 {
		t.Fatalf("%v %+v", err, devs)
	}
	if devs[0].Wait != "install" || !devs[0].Reboot || devs[0].Release.Version != "1.3" {
		t.Fatalf("on a stick UEFI waits: %+v", devs[0])
	}
	if devs[1].Wait != "" || devs[1].Reboot {
		t.Fatalf("dock: %+v", devs[1])
	}
	devs, _ = parseFwUpdates(out, true)
	if devs[0].Wait != "" {
		t.Fatal("installed: UEFI goes")
	}

	oldCmd := cmdlineFile
	cmdlineFile = filepath.Join(t.TempDir(), "cmdline") // a stick
	defer func() { cmdlineFile = oldCmd }()
	var calls [][]string
	old := fwupdRun
	defer func() { fwupdRun = old }()
	done := make(chan bool, 1)
	fwupdRun = func(args ...string) (string, error) {
		calls = append(calls, args)
		switch args[0] {
		case "get-updates":
			return out, nil
		case "update":
			done <- true
		}
		return "", nil
	}
	if r := firmwareUpdate(id2); r["ok"] == true {
		t.Fatal("update before a check")
	}
	if r := firmwareCheck(); r["ok"] != true || len(r["devices"].([]fwDevice)) != 2 {
		t.Fatalf("%v", r)
	}
	if r := firmwareUpdate(id1); r["ok"] == true {
		t.Fatal("UEFI on a stick")
	}
	if r := firmwareUpdate(id2); r["ok"] != true {
		t.Fatalf("%v", r)
	}
	<-done
	for i := 0; i < 100; i++ {
		if s := firmwareStatus(); s["busy"] == "" {
			if s["done"] != id2 || len(s["devices"].([]fwDevice)) != 1 {
				t.Fatalf("%v", s)
			}
			last := calls[len(calls)-1]
			if last[0] != "update" || last[1] != id2 {
				t.Fatalf("%v", last)
			}
			for _, a := range last {
				if a == "-y" || a == "--assume-yes" {
					t.Fatal("never answers yes to an upload")
				}
			}
			return
		}
		select {
		case <-done:
		default:
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("update did not end")
}
