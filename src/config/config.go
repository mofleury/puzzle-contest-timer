// Package config is the only code that touches config.json, the app's settings next to the executable: the ngrok
// authtoken, the tunnel's fixed address, whether the tunnel is used and the local port. Each save replaces the whole file at once.
package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

const (
	fileName         = "config.json"
	DefaultLocalPort = 8080
)

type Config struct {
	Authtoken string `json:"authtoken"`
	// Address is the tunnel's fixed public address, such as https://name.ngrok-free.dev.
	Address string `json:"address"`
	// UseTunnel is off by default: whether a tunnel is wanted depends on the venue, and turning it off keeps the
	// ngrok settings for the next contest that wants it.
	UseTunnel bool `json:"use_tunnel"`
	LocalPort int  `json:"local_port"`
}

// TunnelConfigured tells whether the config names a tunnel to open.
func (c Config) TunnelConfigured() bool {
	return c.Authtoken != "" && c.Address != ""
}

// OpensTunnel tells whether the app opens the tunnel: it is wanted and set up.
func (c Config) OpensTunnel() bool {
	return c.UseTunnel && c.TunnelConfigured()
}

type File struct {
	path string
}

// In gives the config file of the folder.
func In(dir string) File {
	return File{path: filepath.Join(dir, fileName)}
}

func (f File) Path() string {
	return f.path
}

// Load gives the saved config, or the default one (no tunnel, the default local port) if none was saved.
func (f File) Load() (Config, error) {
	config := Config{}
	data, err := os.ReadFile(f.path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return Config{LocalPort: DefaultLocalPort}, err
	default:
		if err := json.Unmarshal(data, &config); err != nil {
			return Config{LocalPort: DefaultLocalPort}, err
		}
	}
	if config.LocalPort == 0 {
		config.LocalPort = DefaultLocalPort
	}
	return config, nil
}

// Save writes a temporary file and renames it over the config, so a crash mid-write leaves the old config whole.
func (f File) Save(config Config) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(f.path), fileName+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, err = temp.Write(append(data, '\n'))
	if err == nil {
		err = temp.Sync()
	}
	if closeErr := temp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(temp.Name(), f.path)
}
