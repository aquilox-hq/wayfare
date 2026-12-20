package runner

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Uses is what one request does with variables that last beyond it.
type Uses struct {
	// Sets are those its scripts set in the environment, the collection or the
	// globals, which later requests can read.
	Sets []string `json:"sets"`
	// Reads are the {{names}} in the request and those its scripts get.
	Reads []string `json:"reads"`
}

// Finding is one line of the checks shown before a run.
type Finding struct {
	// OK is a check that passed; otherwise it is a warning.
	OK   bool   `json:"ok"`
	Text string `json:"text"`
}

// Review is what a plan does with variables, as read from its requests and
// from the text of its scripts.
type Review struct {
	// Uses has one entry for each item, in order.
	Uses     []Uses    `json:"uses"`
	Findings []Finding `json:"findings"`
}

var (
	// scriptCall matches a call such as wa.environment.set('post_id', …). A
	// name that is not a plain string, such as a template with ${…}, is not
	// matched.
	scriptCall  = regexp.MustCompile("\\b(?:wa|pm)\\s*\\.\\s*(environment|collectionVariables|globals|variables)\\s*\\.\\s*(set|get)\\s*\\(\\s*(?:'([^'$\\\\]+)'|\"([^\"$\\\\]+)\"|`([^`$\\\\]+)`)")
	placeholder = regexp.MustCompile(`\{\{\s*([^{}]*?)\s*\}\}`)
)

// scriptUses lists the variables a script sets beyond its own send, those it
// sets for its own send only (wa.variables.set), and those it reads.
func scriptUses(text string) (sets, local, reads []string) {
	for _, m := range scriptCall.FindAllStringSubmatch(text, -1) {
		name := m[3] + m[4] + m[5]
		switch {
		case m[2] == "get":
			reads = add(reads, name)
		case m[1] == "variables":
			local = add(local, name)
		default:
			sets = add(sets, name)
		}
	}
	return sets, local, reads
}

// requestReads lists the {{names}} in every part of a request that is filled.
func requestReads(item Item) []string {
	r := item.Request
	texts := []string{r.URL, r.Token, r.Body}
	if r.Basic != nil {
		texts = append(texts, r.Basic.Username, r.Basic.Password)
	}
	if r.APIKey != nil {
		texts = append(texts, r.APIKey.Name, r.APIKey.Value)
	}
	if r.OAuth2 != nil {
		texts = append(texts, r.OAuth2.TokenURL, r.OAuth2.ClientID, r.OAuth2.ClientSecret, r.OAuth2.Scope)
	}
	for _, h := range r.Headers {
		texts = append(texts, h.Key, h.Value)
	}
	for _, f := range r.Fields {
		texts = append(texts, f.Key)
		if !f.IsFile {
			texts = append(texts, f.Value)
		}
	}
	var names []string
	for _, text := range texts {
		for _, m := range placeholder.FindAllStringSubmatch(text, -1) {
			if m[1] != "" {
				names = add(names, m[1])
			}
		}
	}
	return names
}

func add(names []string, name string) []string {
	if slices.Contains(names, name) {
		return names
	}
	return append(names, name)
}

// Check reads the items, in the order they will be sent, for variables used
// before anything sets them. defined holds the names that have a value before
// the run starts: the environment's, the collection's and the globals'.
//
// It is a hint, not a proof. It reads the text of the scripts, so it does not
// see a name that is built at run time, or a set that happens only on some
// branch.
func Check(items []Item, defined map[string]bool) Review {
	review := Review{Uses: make([]Uses, len(items))}
	// setter holds, for each name, the first request that sets it.
	setter := map[string]int{}
	// pre holds the names that each Before script sets, as they are set before
	// its own request is sent.
	pre := make([][]string, len(items))
	for i, item := range items {
		preSets, preLocal, preReads := scriptUses(item.Pre)
		testSets, _, testReads := scriptUses(item.Tests)
		pre[i] = append(preSets, preLocal...)
		uses := Uses{Reads: requestReads(item)}
		for _, name := range append(preSets, testSets...) {
			uses.Sets = add(uses.Sets, name)
			if _, ok := setter[name]; !ok {
				setter[name] = i
			}
		}
		for _, name := range append(preReads, testReads...) {
			uses.Reads = add(uses.Reads, name)
		}
		review.Uses[i] = uses
	}

	var used, missing []string
	said := map[string]bool{}
	for i, item := range items {
		for _, name := range review.Uses[i].Reads {
			by, set := setter[name]
			switch {
			case slices.Contains(pre[i], name):
				// The request's own Before script sets it.
			case set && by < i:
				if key := fmt.Sprint(by, name); !said[key] {
					said[key] = true
					review.Findings = append(review.Findings, Finding{OK: true, Text: fmt.Sprintf("%s sets %s before %s reads it", items[by].Name, name, item.Name)})
				}
			case defined[name]:
				used = add(used, name)
			case set && by > i:
				review.Findings = append(review.Findings, Finding{Text: fmt.Sprintf("%s reads %s before %s sets it", item.Name, name, items[by].Name)})
			case set:
				review.Findings = append(review.Findings, Finding{Text: fmt.Sprintf("%s reads %s in its request, but only sets it afterwards, in its tests", item.Name, name)})
			default:
				missing = add(missing, name)
			}
		}
	}
	if len(missing) > 0 {
		review.Findings = append(review.Findings, Finding{Text: fmt.Sprintf("No value for %s: the environment does not define it, and no script sets it first", strings.Join(missing, ", "))})
	} else if len(used) > 0 {
		review.Findings = append(review.Findings, Finding{OK: true, Text: fmt.Sprintf("Every other variable used has a value (%s)", strings.Join(used, ", "))})
	}
	return review
}
