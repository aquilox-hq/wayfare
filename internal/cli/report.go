package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"wayfare/internal/store/runs"
)

// report is one to write after the run.
type report struct {
	path   string
	format runs.Format
}

// reportsOf returns the reports asked for. It looks for their folders before
// anything is sent, so that a wrong path does not cost a whole run.
func reportsOf(c choices) ([]report, error) {
	if c.junit != "" && c.junit == c.json {
		return nil, errors.New("--junit and --json name the same file")
	}
	var all []report
	for _, r := range []report{{c.junit, runs.FormatJUnit}, {c.json, runs.FormatJSON}} {
		if r.path == "" {
			continue
		}
		if info, err := os.Stat(filepath.Dir(r.path)); err != nil || !info.IsDir() {
			return nil, fmt.Errorf("there is no folder %s to write the report in", filepath.Dir(r.path))
		}
		all = append(all, r)
	}
	return all, nil
}

func writeReports(reports []report, collection string, run runs.Run) error {
	for _, r := range reports {
		data, err := runs.Report(collection, run, r.format)
		if err != nil {
			return err
		}
		// Others may read it, as a CI server's next step may run as another user.
		if err := os.WriteFile(r.path, data, 0o644); err != nil {
			return fmt.Errorf("could not write the report: %w", err)
		}
	}
	return nil
}
