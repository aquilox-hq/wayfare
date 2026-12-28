// Package appfolders says where the app keeps its files. It knows nothing
// about the rest of the app.
package appfolders

import "path/filepath"

// Folders are where the app keeps its files: under wayfare/ in the user's
// config folder.
type Folders struct {
	Settings    string // Settings is a file, not a folder.
	Collections string
	// Environments sit beside the collections, not inside them: people put
	// collections in Git, and environments hold keys.
	Environments string
	SecretsKey   string // SecretsKey is the file with the key that encrypts the environments' Secret values.
	// TypedSecrets is the file with the secrets typed in saved requests, encrypted.
	// It is not inside the collections either, for the same reason.
	TypedSecrets string
	// Modified is the file that says who last modified each saved request.
	Modified   string
	History    string
	Runs       string
	Session    string // Session is the file that says which tabs were open.
	Extensions string // Extensions is the file that says which were installed.
	Themes     string
	// Agents is the file with the setup of the MCP server, and AgentChanges the
	// folder with the files as they were before an agent changed them.
	Agents       string
	AgentChanges string
}

// In gives the app's folders inside a config folder.
func In(configDir string) Folders {
	root := filepath.Join(configDir, "wayfare")
	return Folders{
		Settings:     filepath.Join(root, "settings.json"),
		Collections:  filepath.Join(root, "collections"),
		Environments: filepath.Join(root, "environments"),
		SecretsKey:   filepath.Join(root, "secrets.key"),
		TypedSecrets: filepath.Join(root, "request-secrets.json"),
		Modified:     filepath.Join(root, "modified.json"),
		History:      filepath.Join(root, "history"),
		Runs:         filepath.Join(root, "runs"),
		Session:      filepath.Join(root, "session.json"),
		Extensions:   filepath.Join(root, "extensions.json"),
		Themes:       filepath.Join(root, "themes"),
		Agents:       filepath.Join(root, "mcp.json"),
		AgentChanges: filepath.Join(root, "agent-changes"),
	}
}
