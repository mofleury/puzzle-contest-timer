// Opens a URL in the laptop's default browser, with the launcher each operating system provides.
package browser

import (
	"errors"
	"os/exec"
	"runtime"
)

var ErrNoLauncher = errors.New("no browser launcher found")

func Open(url string) error {
	name, args, err := Command(runtime.GOOS, url, exec.LookPath)
	if err != nil {
		return err
	}
	cmd := exec.Command(name, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

func Command(goos, url string, lookPath func(string) (string, error)) (string, []string, error) {
	switch goos {
	case "windows":
		// rundll32 rather than "cmd /c start": cmd would split the URL on "&".
		return "rundll32", []string{"url.dll,FileProtocolHandler", url}, nil
	case "darwin":
		return "open", []string{url}, nil
	}
	// wslview first: under WSL, xdg-open may exist yet have no desktop to open the browser on.
	for _, launcher := range []string{"wslview", "xdg-open"} {
		if _, err := lookPath(launcher); err == nil {
			return launcher, []string{url}, nil
		}
	}
	return "", nil, ErrNoLauncher
}
