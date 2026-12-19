package runs

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"time"

	"wayfare/internal/core/runner"
)

// Format is a kind of report.
type Format string

const (
	// FormatJSON is the run as Wayfare keeps it.
	FormatJSON Format = "json"
	// FormatJUnit is the XML that CI servers read, with a suite for each
	// request and a case for each test.
	FormatJUnit Format = "junit"
)

// Extension is the ending of a file name in a format.
func (f Format) Extension() string {
	if f == FormatJUnit {
		return ".xml"
	}
	return ".json"
}

// Report writes a run of a collection in a format.
func Report(collection string, run Run, format Format) ([]byte, error) {
	switch format {
	case FormatJSON:
		data, err := json.MarshalIndent(struct {
			Collection string `json:"collection"`
			Run
		}{collection, run}, "", "  ")
		if err != nil {
			return nil, fmt.Errorf("encode the report: %w", err)
		}
		return append(data, '\n'), nil
	case FormatJUnit:
		return junit(collection, run)
	}
	return nil, fmt.Errorf("%q is not a report format", format)
}

type junitSuites struct {
	XMLName  xml.Name     `xml:"testsuites"`
	Name     string       `xml:"name,attr"`
	Tests    int          `xml:"tests,attr"`
	Failures int          `xml:"failures,attr"`
	Skipped  int          `xml:"skipped,attr"`
	Time     string       `xml:"time,attr"`
	Suites   []junitSuite `xml:"testsuite"`
}

type junitSuite struct {
	Name      string      `xml:"name,attr"`
	Tests     int         `xml:"tests,attr"`
	Failures  int         `xml:"failures,attr"`
	Skipped   int         `xml:"skipped,attr"`
	Time      string      `xml:"time,attr"`
	Timestamp string      `xml:"timestamp,attr,omitempty"`
	Cases     []junitCase `xml:"testcase"`
}

type junitCase struct {
	Name      string        `xml:"name,attr"`
	ClassName string        `xml:"classname,attr"`
	Time      string        `xml:"time,attr"`
	Failure   *junitFailure `xml:"failure"`
	Skipped   *struct{}     `xml:"skipped"`
}

type junitFailure struct {
	Message string `xml:"message,attr"`
	Text    string `xml:",chardata"`
}

func seconds(ms float64) string { return fmt.Sprintf("%.3f", ms/1000) }

func junit(collection string, run Run) ([]byte, error) {
	name := collection
	if run.Folder != "" {
		name += "/" + run.Folder
	}
	all := junitSuites{Name: name, Time: seconds(float64(run.Summary.Millis))}
	for _, step := range run.Steps {
		suite := junitSuite{Name: step.Name, Time: seconds(step.Duration)}
		if run.Iterations > 1 {
			suite.Name = fmt.Sprintf("%s (iteration %d)", step.Name, step.Iteration+1)
		}
		if run.At > 0 {
			suite.Timestamp = time.UnixMilli(run.At).UTC().Format("2006-01-02T15:04:05")
		}
		// The request itself is a case when it has no tests to stand for it, or
		// when it did not reach them.
		request := junitCase{Name: step.Method + " " + step.Name, ClassName: name, Time: suite.Time}
		switch {
		case step.State == runner.NotRun:
			request.Skipped = &struct{}{}
			suite.Cases = append(suite.Cases, request)
		case step.Failure != "":
			request.Failure = &junitFailure{Message: step.Failure, Text: step.Failure}
			suite.Cases = append(suite.Cases, request)
		case len(step.Tests) == 0:
			suite.Cases = append(suite.Cases, request)
		}
		for _, t := range step.Tests {
			c := junitCase{Name: t.Name, ClassName: name + "." + step.Name, Time: "0.000"}
			switch {
			case t.Skipped:
				c.Skipped = &struct{}{}
			case !t.Passed:
				c.Failure = &junitFailure{Message: t.Error, Text: t.Error}
			}
			suite.Cases = append(suite.Cases, c)
		}
		for _, c := range suite.Cases {
			suite.Tests++
			if c.Failure != nil {
				suite.Failures++
			}
			if c.Skipped != nil {
				suite.Skipped++
			}
		}
		all.Tests += suite.Tests
		all.Failures += suite.Failures
		all.Skipped += suite.Skipped
		all.Suites = append(all.Suites, suite)
	}
	data, err := xml.MarshalIndent(all, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode the report: %w", err)
	}
	return append([]byte(xml.Header), append(data, '\n')...), nil
}
