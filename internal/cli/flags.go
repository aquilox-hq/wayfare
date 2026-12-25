package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"wayfare/internal/core/engine"
	"wayfare/internal/store/settings"
)

// variable is one given with --var or --var-env.
type variable struct{ name, value string }

// choices are what the user asked for.
type choices struct {
	collection string // A folder, an exported file, or the name of one of the app's collections.
	folder     string
	env        string     // An environment's file, or its name.
	variables  []variable // In the order given, so that the last of a name wins.
	iterations int
	delay      int
	bail       bool
	timeout    int
	insecure   bool
	// noRedirects shows a 3xx response as it arrives.
	noRedirects bool
	retries     int
	outputs     []string // Where to write each report. Its ending says its format.
	detail      detail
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
	var quiet, verbose bool
	// A flag with a letter of its own has two names for the same place.
	for _, name := range []string{"e", "env"} {
		flags.StringVar(&c.env, name, "", "")
	}
	for _, name := range []string{"o", "output"} {
		flags.Func(name, "", func(path string) error {
			c.outputs = append(c.outputs, path)
			return nil
		})
	}
	for _, name := range []string{"q", "quiet"} {
		flags.BoolVar(&quiet, name, false, "")
	}
	for _, name := range []string{"v", "verbose"} {
		flags.BoolVar(&verbose, name, false, "")
	}
	flags.Func("var", "", collect(false))
	flags.Func("var-env", "", collect(true))
	flags.IntVar(&c.iterations, "iterations", 1, "")
	flags.IntVar(&c.delay, "delay", 0, "")
	flags.BoolVar(&c.bail, "bail", false, "")
	flags.IntVar(&c.timeout, "timeout", settings.Defaults().Timeout, "")
	flags.BoolVar(&c.insecure, "insecure", false, "")
	flags.BoolVar(&c.noRedirects, "no-redirects", !settings.Defaults().FollowRedirects, "")
	flags.IntVar(&c.retries, "retries", settings.Defaults().Retries, "")
	// Parse stops at the first word that is not a flag, so it goes on after each,
	// and the flags may stand on either side of the collection.
	var words []string
	for rest := args; ; {
		if err := flags.Parse(rest); err != nil {
			return c, err
		}
		if flags.NArg() == 0 {
			break
		}
		words = append(words, flags.Arg(0))
		rest = flags.Args()[1:]
	}
	if len(words) != 1 {
		// The words are not in the error, as one may be a part of a secret.
		return c, errors.New("give one collection, in quotes if there is a space in it")
	}
	c.collection = words[0]
	if c.timeout < 0 || c.timeout > settings.MaxTimeout {
		return c, fmt.Errorf("--timeout must be from 0 to %d seconds", settings.MaxTimeout)
	}
	if c.retries < 0 || c.retries > engine.MaxRetries {
		return c, fmt.Errorf("--retries must be from 0 to %d", engine.MaxRetries)
	}
	switch {
	case quiet && verbose:
		return c, errors.New("--quiet and --verbose cannot be used together")
	case quiet:
		c.detail = failuresOnly
	case verbose:
		c.detail = everyTest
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
