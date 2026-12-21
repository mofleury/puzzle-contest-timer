package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mofleury/puzzle-contest-timer/config"
)

func TestLoadWithoutAFileGivesNoTunnelAndTheDefaultPort(t *testing.T) {
	got, err := config.In(t.TempDir()).Load()
	if err != nil {
		t.Fatal(err)
	}
	if got != (config.Config{LocalPort: 8080}) || got.TunnelConfigured() || got.OpensTunnel() {
		t.Errorf("got %+v", got)
	}
}

func TestSavedConfigLoadsBack(t *testing.T) {
	file := config.In(t.TempDir())
	want := config.Config{Authtoken: "token", Address: "https://name.ngrok-free.dev", LocalPort: 9090}
	if err := file.Save(want); err != nil {
		t.Fatal(err)
	}
	got, err := file.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got != want || !got.TunnelConfigured() {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestSaveReplacesTheWholeFileAndLeavesNoTemporaryFile(t *testing.T) {
	dir := t.TempDir()
	file := config.In(dir)
	if err := file.Save(config.Config{Authtoken: "a much longer first authtoken", Address: "https://first.ngrok-free.dev"}); err != nil {
		t.Fatal(err)
	}
	if err := file.Save(config.Config{Authtoken: "short", Address: "https://b.ngrok-free.dev", LocalPort: 8080}); err != nil {
		t.Fatal(err)
	}
	got, err := file.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.Authtoken != "short" || got.Address != "https://b.ngrok-free.dev" {
		t.Errorf("got %+v", got)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "config.json" {
		t.Errorf("folder holds %v, want only config.json", entries)
	}
}

func TestLoadUsesTheJSONKeysOfTheDesign(t *testing.T) {
	dir := t.TempDir()
	content := `{"authtoken": "tok", "address": "https://x.ngrok-free.dev", "use_tunnel": true, "local_port": 8181}`
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := config.In(dir).Load()
	if err != nil {
		t.Fatal(err)
	}
	if got != (config.Config{Authtoken: "tok", Address: "https://x.ngrok-free.dev", UseTunnel: true, LocalPort: 8181}) {
		t.Errorf("got %+v", got)
	}
}

func TestTheTunnelOpensOnlyWhenWantedAndSetUp(t *testing.T) {
	setUp := config.Config{Authtoken: "tok", Address: "https://x.ngrok-free.dev"}
	wantedNotSetUp := config.Config{UseTunnel: true, Address: "https://x.ngrok-free.dev"}
	wantedAndSetUp := setUp
	wantedAndSetUp.UseTunnel = true
	for _, tc := range []struct {
		cfg  config.Config
		want bool
	}{{setUp, false}, {wantedNotSetUp, false}, {wantedAndSetUp, true}} {
		if got := tc.cfg.OpensTunnel(); got != tc.want {
			t.Errorf("%+v opens the tunnel: %v, want %v", tc.cfg, got, tc.want)
		}
	}
}

func TestLoadReportsABrokenFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := config.In(dir).Load()
	if err == nil {
		t.Fatal("no error")
	}
	if got.LocalPort != 8080 {
		t.Errorf("port %d, want the default", got.LocalPort)
	}
}
