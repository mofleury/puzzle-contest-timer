package browser_test

import (
	"errors"
	"os/exec"
	"slices"
	"testing"

	"github.com/mofleury/puzzle-contest-timer/browser"
)

const url = "http://127.0.0.1:8080/?a=1&b=2"

func installed(launchers ...string) func(string) (string, error) {
	return func(name string) (string, error) {
		if slices.Contains(launchers, name) {
			return "/usr/bin/" + name, nil
		}
		return "", exec.ErrNotFound
	}
}

func TestCommandPerOperatingSystem(t *testing.T) {
	cases := []struct {
		goos      string
		installed []string
		wantName  string
		wantArgs  []string
	}{
		{"windows", nil, "rundll32", []string{"url.dll,FileProtocolHandler", url}},
		{"darwin", nil, "open", []string{url}},
		{"linux", []string{"xdg-open"}, "xdg-open", []string{url}},
		{"linux", []string{"xdg-open", "wslview"}, "wslview", []string{url}},
		{"freebsd", []string{"xdg-open"}, "xdg-open", []string{url}},
	}
	for _, c := range cases {
		name, args, err := browser.Command(c.goos, url, installed(c.installed...))
		if err != nil || name != c.wantName || !slices.Equal(args, c.wantArgs) {
			t.Errorf("%s with %v: got %q %q %v", c.goos, c.installed, name, args, err)
		}
	}
}

func TestCommandWithoutLauncherFails(t *testing.T) {
	if _, _, err := browser.Command("linux", url, installed()); !errors.Is(err, browser.ErrNoLauncher) {
		t.Errorf("got %v", err)
	}
}
