package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"wayfare/internal/store/diskfile"
	"wayfare/internal/store/runs"
)

// report is one to write after the run.
type report struct {
	path   string
	format runs.Format
}

// reportsOf returns the reports asked for. It looks for their folders before
// anything is sent, so that a wrong path does not cost a whole run.
func reportsOf(outputs []string) ([]report, error) {
	var all []report
	for _, path := range outputs {
		r := report{path: path}
		switch strings.ToLower(filepath.Ext(path)) {
		case runs.FormatJSON.Extension():
			r.format = runs.FormatJSON
		case runs.FormatJUnit.Extension():
			r.format = runs.FormatJUnit
		default:
			return nil, fmt.Errorf("--output %s: its name must end in .json, or in .xml for JUnit", path)
		}
		if info, err := os.Stat(filepath.Dir(path)); err != nil || !info.IsDir() {
			return nil, fmt.Errorf("there is no folder %s to write the report in", filepath.Dir(path))
		}
		if slices.ContainsFunc(all, func(other report) bool { return filepath.Clean(other.path) == filepath.Clean(path) }) {
			return nil, fmt.Errorf("--output %s is given twice", path)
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

// writeTemporary writes the report of a run for which none was asked, and
// returns where. Its name is new each time and only the user can read it, as the
// temporary folder may be shared, and a failed test may quote a response.
func writeTemporary(collection string, run runs.Run) (path string, err error) {
	data, err := runs.Report(collection, run, runs.FormatJSON)
	if err != nil {
		return "", err
	}
	file, err := os.CreateTemp("", "wayfare-cli-"+diskfile.Slug(collection, "collection")+"-*"+runs.FormatJSON.Extension())
	if err != nil {
		return "", err
	}
	_, err = file.Write(data)
	if err = errors.Join(err, file.Close()); err != nil {
		return "", errors.Join(err, os.Remove(file.Name()))
	}
	return file.Name(), nil
}
