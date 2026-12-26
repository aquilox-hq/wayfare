//go:build production

package catalogue

// Address is where the app reads the catalogue.
func Address() string {
	return published
}
