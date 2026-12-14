package main

import (
	"os"
	"path/filepath"
	"testing"
)

const lpinfoSample = `Device: uri = usb://Brother/HL-L2350DW%20series?serial=E78123
        class = direct
        info = Brother HL-L2350DW series
        make-and-model = Brother HL-L2350DW series
        device-id = MFG:Brother;CMD:PJL,PCL,PCLXL,URF;MDL:HL-L2350DW series;CLS:PRINTER;
        location =
Device: uri = ipp://192.168.1.20/ipp/print
        class = network
        info = HP LaserJet M110we
        make-and-model = HP LaserJet M110we
        device-id =
        location =
Device: uri = socket
        class = network
        info = AppSocket/HP JetDirect
        make-and-model = Unknown
        device-id =
`

func TestParseLpinfo(t *testing.T) {
	d := parseLpinfoDevices(lpinfoSample)
	if len(d) != 3 || d[0].Class != "direct" || d[0].URI != "usb://Brother/HL-L2350DW%20series?serial=E78123" ||
		d[0].DeviceID == "" || d[1].Info != "HP LaserJet M110we" || d[2].MakeModel != "Unknown" {
		t.Fatalf("%+v", d)
	}
	drv := parseLpinfoDrivers(`drv:///hpcups.drv/hp-laserjet_m110.ppd HP LaserJet M110, hpcups 3.25.2
gutenprint.5.3://brother-hl-l2350dw/expert Brother HL-L2350DW - CUPS+Gutenprint v5.3.5
drv:///brlaser.drv/brl2350.ppd Brother HL-L2350DW series, using brlaser v6
foomatic-db-compressed-ppds:0/ppd/foomatic-ppd/Brother-HL-L2350DW-Postscript.ppd Brother HL-L2350DW Foomatic/Postscript (recommended)
`)
	if len(drv) != 4 {
		t.Fatalf("%+v", drv)
	}
	best, ok := bestDriver(drv[1:])
	if !ok || best.Name != "drv:///brlaser.drv/brl2350.ppd" {
		t.Fatalf("best %+v", best)
	}
	if _, ok := bestDriver(nil); ok {
		t.Fatal("no drivers")
	}
}

func TestAddressURI(t *testing.T) {
	for in, want := range map[string]string{
		"192.168.1.20":               "ipp://192.168.1.20/ipp/print",
		"printer.local":              "ipp://printer.local/ipp/print",
		"192.168.1.20:631":           "ipp://192.168.1.20:631/ipp/print",
		"socket://10.0.0.5:9100":     "socket://10.0.0.5:9100",
		"ipps://p.example/ipp/print": "ipps://p.example/ipp/print",
	} {
		if got, err := addressURI(in); err != nil || got != want {
			t.Errorf("%q: %q %v", in, got, err)
		}
	}
	for _, bad := range []string{"", "a b", "file:///etc/passwd", "lpd://x", "x;rm", "'x'", "http://"} {
		if _, err := addressURI(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestQueueNameAndSavedPrinters(t *testing.T) {
	if n := queueName("Brother HL-L2350DW series", map[string]bool{}); n != "Brother_HL-L2350DW_series" {
		t.Fatal(n)
	}
	if n := queueName("HP LaserJet", map[string]bool{"hp_laserjet": true}); n != "HP_LaserJet_2" {
		t.Fatal(n)
	}
	if n := queueName("###", nil); n != "Printer" {
		t.Fatal(n)
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := storeSavedPrinters([]savedPrinter{{Name: "P1", URI: "ipp://x/ipp/print", Model: "everywhere"}}); err != nil {
		t.Fatal(err)
	}
	if !printerSaved("P1") || printerSaved("P2") {
		t.Fatal("saved list")
	}
	if _, err := os.Stat(filepath.Join(home, "oros", "data", "printers.json")); err != nil {
		t.Fatal(err)
	}
	if !allowedModel.MatchString("drv:///brlaser.drv/brl2350.ppd") || allowedModel.MatchString("x y") {
		t.Fatal("model check")
	}
	if r := printersAdd("", "", "", "bad address"); r["ok"] != false {
		t.Fatal("bad address added")
	}
	if r := printersAdd("usb://x", "", "", ""); r["ok"] != false {
		t.Fatal("added without a driver")
	}
	if r := printersAdd("usb://x", "x y;", "", ""); r["ok"] != false {
		t.Fatal("bad driver accepted")
	}
}
