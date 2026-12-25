package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"wayfare/internal/store/settings"
)

// variable is one given with --var or --var-env.
type variable struct{ name, value string }

// choices are what the user asked for.
type choices struct {
	dir        string // The collection's folder.
	folder     string
	envFile    string
	variables  []variable // In the order given, so that the last of a name wins.
	iterations int
	delay      int
	bail       bool
	timeout    int
	insecure   bool
	junit      string // Where to write each report, or empty for none.
	json       string
}

func parse(args []string) (choices, error) {
	var c choices
	// Read after the flags, as the flag package would put the whole of a wrong
	// one in its error, and it may hold a secret.
	type given struct {
		text    string
		fromEnv bool
	}
	var variables []given
	collect := func(fromEnv bool) func(string) error {
		return func(text string) error {
			variables = append(variables, given{text, fromEnv})
			return nil
		}
	}

	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	flags.SetOutput(io.Discard) // Run prints the error, and its own usage.
	flags.StringVar(&c.folder, "folder", "", "")
	flags.StringVar(&c.envFile, "env-file", "", "")
	flags.Func("var", "", collect(false))
	flags.Func("var-env", "", collect(true))
	flags.IntVar(&c.iterations, "iterations", 1, "")
	flags.IntVar(&c.delay, "delay", 0, "")
	flags.BoolVar(&c.bail, "bail", false, "")
	flags.IntVar(&c.timeout, "timeout", settings.Defaults().Timeout, "")
	flags.BoolVar(&c.insecure, "insecure", false, "")
	flags.StringVar(&c.junit, "junit", "", "")
	flags.StringVar(&c.json, "json", "", "")
	if err := flags.Parse(args); err != nil {
		return c, err
	}
	if flags.NArg() != 1 {
		return c, errors.New("give one collection folder, after the flags")
	}
	c.dir = flags.Arg(0)
	if c.timeout < 0 || c.timeout > settings.MaxTimeout {
		return c, fmt.Errorf("--timeout must be from 0 to %d seconds", settings.MaxTimeout)
	}

	for _, v := range variables {
		read := variableOf
		if v.fromEnv {
			read = variableFromEnv
		}
		got, err := read(v.text)
		if err != nil {
			return c, err
		}
		c.variables = append(c.variables, got)
	}
	return c, nil
}

func variableOf(text string) (variable, error) {
	name, value, ok := strings.Cut(text, "=")
	if name = strings.TrimSpace(name); !ok || name == "" {
		return variable{}, errors.New("--var must be name=value")
	}
	return variable{name, value}, nil
}

func variableFromEnv(text string) (variable, error) {
	name, from, ok := strings.Cut(text, "=")
	if name = strings.TrimSpace(name); !ok || name == "" || from == "" {
		return variable{}, errors.New("--var-env must be name=VAR")
	}
	// An empty one is refused too: it is what a pipeline gives for a secret that
	// it does not have.
	value := os.Getenv(from)
	if value == "" {
		// from is not quoted: with token=$TOKEN written for token=TOKEN, it is
		// the secret itself.
		return variable{}, fmt.Errorf("--var-env %s: the environment variable is not set, or is empty; give its name, without a $", name)
	}
	return variable{name, value}, nil
}
