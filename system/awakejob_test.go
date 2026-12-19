package main

import (
	"errors"
	"testing"
	"time"
)

func TestLongJobHoldsSleepNotTheScreen(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	if r := handle(request{Cmd: "ping", Job: true}); r["ok"] != true {
		t.Fatalf("ping: %v", r)
	}
	if !jobHeld(time.Now()) || awakeHeld(time.Now()) {
		t.Fatal("a job ping holds sleep only, not swayidle")
	}
	if jobHeld(time.Now().Add(awakeFresh + time.Second)) {
		t.Fatal("a job hold not renewed must end")
	}
	// Keep awake already holds everything: no second hold.
	handle(request{Cmd: "ping", Awake: true, Job: true})
	if jobHeld(time.Now()) || !awakeHeld(time.Now()) {
		t.Fatal("Keep awake on: the job file goes")
	}
	handle(request{Cmd: "ping"})
	if jobHeld(time.Now()) || awakeHeld(time.Now()) {
		t.Fatal("a plain ping ends both")
	}
}

func TestJobStepTakesAndLetsGo(t *testing.T) {
	takes, lets := 0, 0
	old := jobInhibit
	defer func() { jobInhibit = old }()
	jobInhibit = func() (func(), error) { takes++; return func() { lets++ }, nil }
	r := jobStep(true, nil)
	r = jobStep(true, r)
	if takes != 1 || r == nil {
		t.Fatalf("one block while held: takes %d", takes)
	}
	r = jobStep(false, r)
	if lets != 1 || r != nil {
		t.Fatalf("let go once: %d", lets)
	}
	jobInhibit = func() (func(), error) { return nil, errors.New("no bus") }
	if jobStep(true, nil) != nil {
		t.Fatal("a failed block holds nothing (tried again next look)")
	}
}
