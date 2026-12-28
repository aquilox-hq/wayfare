package script

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

var codeBlock = regexp.MustCompile("(?s)```(js|json)\n(.*?)```")

// The examples of docs/scripts.md are run as they are written, each on the
// response that the guide shows before it, so that none stops working unseen.
func TestTheExamplesOfTheGuideWork(t *testing.T) {
	guide, err := os.ReadFile("../../../docs/scripts.md")
	if err != nil {
		t.Fatal(err)
	}
	// what the server answers where the guide says so in words, by the heading
	answers := map[string]struct {
		status     int
		line, body string
	}{
		"An error you expect":            {404, "404 Not Found", `{"error":"not found"}`},
		"Pass an id to the next request": {201, "201 Created", ""},
	}
	ran := 0
	for _, section := range regexp.MustCompile(`(?m)^##+ `).Split(string(guide), -1) {
		heading, _, _ := strings.Cut(section, "\n")
		in := after()
		if answer, ok := answers[heading]; ok {
			in.Response.Status, in.Response.Line, in.Response.Body = answer.status, answer.line, answer.body
		}
		for _, block := range codeBlock.FindAllStringSubmatch(section, -1) {
			language, code := block[1], block[2]
			if language == "json" {
				in.Response.Body = code
				continue
			}
			ran++
			t.Run(heading, func(t *testing.T) {
				run := in
				if strings.HasPrefix(code, "// Before request") {
					run = before()
				} else {
					run.Response.Size = int64(len(run.Response.Body))
					run.Response.Shown = run.Response.Size
				}
				r := Run(t.Context(), code, run)
				if r.Error != "" {
					t.Error(r.Error)
				}
				for _, test := range r.Tests {
					if !test.Passed {
						t.Errorf("%s: %s", test.Name, test.Error)
					}
				}
			})
		}
	}
	if ran < 10 {
		t.Errorf("only %d examples were found", ran)
	}
}
