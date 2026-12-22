package config

import (
	"encoding/json"
	"testing"
)

func saved(r Run) bool {
	b, _ := json.Marshal(r.Config)
	var c Config
	json.Unmarshal(b, &c)
	return c.LoadArcDPS
}

func TestNewRun(t *testing.T) {
	cases := []struct {
		name      string
		saved     bool
		args      []string
		wantRun   bool
		wantSaved bool
	}{
		{"no flag, on", true, nil, true, true},
		{"no flag, off", false, nil, false, false},
		{"-noarc keeps saved on", true, []string{"-noarc"}, false, true},
		{"--noarc keeps saved on", true, []string{"--noarc"}, false, true},
		{"-arc keeps saved off", false, []string{"-arc"}, true, false},
		{"--arc keeps saved off", false, []string{"--arc"}, true, false},
		{"last flag wins", true, []string{"-noarc", "-arc"}, true, true},
		{"other args ignored", true, []string{"-foo"}, true, true},
	}
	for _, c := range cases {
		r := NewRun(Config{LoadArcDPS: c.saved, GamePath: "x"}, c.args)
		// e.g. a detected path or the last build is saved during this run
		r.Config.LastGameBuild = 5
		if r.LoadArc != c.wantRun || saved(r) != c.wantSaved {
			t.Errorf("%s: run %v saved %v", c.name, r.LoadArc, saved(r))
		}
	}
}

func TestSetLoadArcByHand(t *testing.T) {
	r := NewRun(Config{LoadArcDPS: true}, []string{"-noarc"})
	r.SetLoadArc(true)
	if !r.LoadArc || !saved(r) {
		t.Fatal("hand change to on")
	}
	r = NewRun(Config{LoadArcDPS: true}, []string{"-arc"})
	r.SetLoadArc(false)
	if r.LoadArc || saved(r) {
		t.Fatal("hand change to off must be saved")
	}
}
