package envtransfer

import (
	"errors"
	"strings"

	"wayfare/internal/store/environment"
)

// Bruno keeps an environment as a .bru file: a `vars { name: value }` block, and
// a `vars:secret [ names ]` block that holds the names of secrets and never
// their values. A name with ~ before it is switched off. A value of several
// lines is written between ''' lines. The name of the file is the name of the
// environment.

const (
	multiline = "'''"
	indent    = "  "
	off       = "~"
)

func encodeBruno(e environment.Environment) string {
	var plain, secrets []string
	for _, v := range e.Variables {
		mark := ""
		if v.Off {
			mark = off
		}
		if v.Secret {
			secrets = append(secrets, indent+mark+v.Key)
			continue
		}
		plain = append(plain, indent+mark+v.Key+": "+brunoValue(v.Value))
	}
	var b strings.Builder
	b.WriteString("vars {\n")
	for _, line := range plain {
		b.WriteString(line + "\n")
	}
	b.WriteString("}\n")
	if len(secrets) > 0 {
		b.WriteString("vars:secret [\n" + strings.Join(secrets, ",\n") + "\n]\n")
	}
	return b.String()
}

func brunoValue(value string) string {
	if !strings.ContainsAny(value, "\r\n") {
		return value
	}
	var b strings.Builder
	b.WriteString(multiline + "\n")
	for _, line := range strings.Split(strings.ReplaceAll(value, "\r\n", "\n"), "\n") {
		b.WriteString(indent + indent + line + "\n")
	}
	b.WriteString(indent + multiline)
	return b.String()
}

// decodeBruno reads the blocks it knows, and skips the rest: annotations,
// colours, what an environment extends, and external secrets.
func decodeBruno(text string) (environment.Environment, error) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	e := environment.Environment{Variables: []environment.Variable{}}
	found := false
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		switch {
		case line == "vars {" || line == "vars{":
			found = true
			i = readVars(lines, i+1, &e)
		case strings.HasPrefix(line, "vars:secret") && strings.HasSuffix(line, "["):
			found = true
			i = readSecrets(lines, i+1, &e)
		case strings.HasPrefix(line, "vars:externalsecrets:") && strings.HasSuffix(line, "{"):
			i = skipTo(lines, i+1, "}")
		}
	}
	if !found {
		return environment.Environment{}, errors.New("not a Bruno environment: it has no vars block")
	}
	return e, nil
}

// skipTo returns the index of the first line, from i onwards, that equals end.
func skipTo(lines []string, i int, end string) int {
	for ; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == end {
			return i
		}
	}
	return len(lines)
}

// readVars reads the pairs up to the closing brace, and returns its index.
func readVars(lines []string, i int, e *environment.Environment) int {
	for ; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		switch {
		case line == "}":
			return i
		case line == "" || strings.HasPrefix(line, "@") && !strings.Contains(line, multiline):
			continue
		case strings.HasPrefix(line, "@"):
			// An annotation with a text of several lines ends on a line of its own.
			if strings.Count(line, multiline)%2 == 1 {
				i = skipTo(lines, i+1, multiline+")")
			}
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		disabled := strings.HasPrefix(key, off)
		key = strings.TrimPrefix(key, off)
		value = strings.TrimSpace(value)
		if value == multiline {
			var block []string
			for i++; i < len(lines) && strings.TrimSpace(lines[i]) != multiline; i++ {
				block = append(block, strings.TrimPrefix(lines[i], indent+indent))
			}
			value = strings.TrimRight(strings.Join(block, "\n"), "\r")
		}
		if key != "" {
			e.Variables = append(e.Variables, environment.Variable{Key: key, Value: value, Off: disabled})
		}
	}
	return i
}

// readSecrets reads the names up to the closing bracket, and returns its index.
func readSecrets(lines []string, i int, e *environment.Environment) int {
	for ; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "]" {
			return i
		}
		if strings.HasPrefix(line, "@") {
			continue
		}
		for _, name := range strings.Split(line, ",") {
			name = strings.TrimSpace(name)
			disabled := strings.HasPrefix(name, off)
			if name = strings.TrimPrefix(name, off); name != "" {
				e.Variables = append(e.Variables, environment.Variable{Key: name, Off: disabled, Secret: true})
			}
		}
	}
	return i
}
