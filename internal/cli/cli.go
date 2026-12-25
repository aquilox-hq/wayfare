// Package cli is the command wayfare-cli: it runs a saved collection, prints
// how each request went, and says with its exit code whether all passed.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
)

// The exit codes.
const (
	exitPassed = 0
	exitFailed = 1 // A request was not sent, or a script or a test failed.
	exitError  = 2 // The run could not start or was stopped, or a report could not be written.
)

// version is the release's tag, set as the command is built for one.
var version = "dev"

const usage = `Run a saved Wayfare collection, and check its tests.

Usage:
  wayfare-cli run [flags] <collection folder>
  wayfare-cli --version

Flags, which go before the folder:
  --folder <name>       Run one folder of the collection.
  --env-file <file>     Take variables from an environment's YAML file.
  --var name=value      Set a variable. May be repeated.
  --var-env name=VAR    Set a variable from the environment variable VAR, so
                        that a secret is not in the command. May be repeated.
  --iterations <n>      Go through the requests n times. The default is 1.
  --delay <ms>          Wait after each request.
  --bail                Stop at the first failure.
  --timeout <s>         The time limit of a request. The default is 30; 0 is none.
  --insecure            Do not check TLS certificates.
  --junit <file>        Write a report as JUnit XML, which CI servers read.
  --json <file>         Write a report as JSON.

Exit codes:
  0  Every request passed.
  1  A request was not sent, or a script or a test failed.
  2  The run could not start, was stopped before its end, or a report could not
     be written.
`

// Run runs the command with its arguments, and returns its exit code.
// Cancelling ctx stops the run.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitError
	}
	switch args[0] {
	case "help", "-h", "-help", "--help":
		fmt.Fprint(stdout, usage)
		return exitPassed
	case "version", "-version", "--version":
		fmt.Fprintln(stdout, "wayfare-cli", version)
		return exitPassed
	case "run":
	default:
		fmt.Fprintf(stderr, "Error: there is no command %q. See wayfare-cli help.\n", args[0])
		return exitError
	}

	choices, err := parse(args[1:])
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(stdout, usage)
		return exitPassed
	}
	if err != nil {
		fmt.Fprintf(stderr, "Error: %s. See wayfare-cli help.\n", plain(err.Error()))
		return exitError
	}
	code, err := run(ctx, choices, stdout, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "Error: %s.\n", plain(err.Error()))
		return exitError
	}
	return code
}
