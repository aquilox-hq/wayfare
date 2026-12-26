//go:build !production

package catalogue

import "os"

// Address is where the app reads the catalogue. Under wails3 dev it is the
// project's own extensions/, which Vite serves (frontend/vite.config.ts), so that an
// extension can be tried before it is published.
func Address() string {
	if vite := os.Getenv("FRONTEND_DEVSERVER_URL"); vite != "" {
		return vite + "/extensions"
	}
	return published
}
