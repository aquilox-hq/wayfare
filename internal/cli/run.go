package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strings"
	"time"

	"wayfare/internal/core/cookies"
	"wayfare/internal/core/engine"
	"wayfare/internal/core/runner"
	"wayfare/internal/core/script"
	"wayfare/internal/core/sending"
	"wayfare/internal/store/bodies"
	"wayfare/internal/store/environment"
	"wayfare/internal/store/runs"
	"wayfare/internal/store/settings"
	"wayfare/internal/store/storage"
)

// run sends what was chosen, and returns the exit code. An error means that
// nothing was sent, or that a report could not be written.
func run(ctx context.Context, c choices, stdout, stderr io.Writer) (int, error) {
	library, err := storage.ReadCollection(c.dir)
	if err != nil {
		return 0, fmt.Errorf("could not read the collection: %w", err)
	}
	// One request less would look like a pass, so none is sent.
	if len(library.Problems) > 0 {
		return 0, fmt.Errorf("could not read the whole collection: %s", strings.Join(library.Problems, "; "))
	}
	collection := library.Collections[0]
	saved, err := chosen(library, collection, c.folder)
	if err != nil {
		return 0, err
	}
	env, err := environmentOf(c)
	if err != nil {
		return 0, err
	}

	plan := runner.Plan{Iterations: c.iterations, Delay: c.delay, StopOnFailure: c.bail}
	for _, s := range saved {
		signIn := library.SignInFor(s.Request, path.Dir(s.Path))
		if missing := storage.MissingSecret(signIn); missing != "" {
			// Only a warning, as a test may expect a 401.
			fmt.Fprintf(stderr, "Warning: %s %s. A typed secret is not saved: use a {{variable}}, and set it with --var-env.\n", plain(s.Request.Name), missing)
		}
		plan.Items = append(plan.Items, runner.Item{
			Path: s.Path, Name: s.Request.Name,
			Request: withSettings(storage.Outgoing(s.Request, signIn), c),
			Pre:     s.Request.Pre, Tests: s.Request.Tests,
		})
	}
	if err := plan.Check(); err != nil {
		return 0, err
	}

	reports, err := reportsOf(c)
	if err != nil {
		return 0, err
	}

	kept := bodies.New(os.TempDir())
	defer kept.Close()
	client := sending.Client{Jars: &cookies.Jars{}, Bodies: kept}
	// What the scripts change goes from one request to the next, and is gone
	// after the run.
	scopes := new(script.Memory).Scopes(collection.Name, env.Values())
	send := func(ctx context.Context, item runner.Item) (runner.Outcome, error) {
		sent, _, err := client.Send(ctx, item.Request, sending.Scripts{Pre: item.Pre, Tests: item.Tests}, sending.Context{
			Collection: collection.Name,
			// Always, or a login script that saves its token would fail.
			HasEnvironment: true,
			Scopes:         &scopes,
		})
		client.Release(sent.Response.BodyID)
		return runner.Outcome(sent), err
	}

	out := newPrinter(stdout, plan)
	out.heading(collection.Name, c.folder)
	steps := make([]runs.Step, len(plan.Items)*plan.Iterations)
	report := func(step runner.Step) {
		steps[step.Iteration*len(plan.Items)+step.Index] = runs.StepOf(step, plan.Items[step.Index])
		out.step(step)
	}
	started := time.Now()
	summary := new(runner.Runner).Run(ctx, plan, send, report)
	out.summary(summary)
	// A stopped run is reported too, with the rest as not run.
	err = writeReports(reports, collection.Name, runs.Run{
		At: started.UnixMilli(), Folder: c.folder, Environment: env.Name,
		Iterations: plan.Iterations, Delay: plan.Delay, StopOnFailure: plan.StopOnFailure,
		Summary: summary, Steps: steps,
	})
	if err != nil {
		return 0, err
	}
	switch {
	case ctx.Err() != nil && summary.NotRun > 0:
		fmt.Fprintln(stderr, "Error: the run was stopped before its end.")
		return exitError, nil
	case summary.Failed > 0:
		return exitFailed, nil
	}
	return exitPassed, nil
}

// chosen returns the requests to run, in the order of the app's runner: those
// in no folder, and then each folder's. With a folder, it returns only those.
func chosen(library storage.Library, collection storage.Collection, folder string) ([]storage.Saved, error) {
	folders := append([]string{""}, collection.Folders...)
	if folder != "" {
		folders = []string{folder}
	}
	var all []storage.Saved
	for _, name := range folders {
		for _, s := range library.Requests {
			if s.Folder == name {
				all = append(all, s)
			}
		}
	}
	if len(all) > 0 {
		return all, nil
	}
	if folder != "" {
		return nil, fmt.Errorf("there are no requests in a folder %q of %s", folder, collection.Name)
	}
	return nil, errors.New("there are no requests in this collection")
}

// environmentOf returns the environment of the file, with the variables given as
// flags set in it. It is never saved.
func environmentOf(c choices) (environment.Environment, error) {
	var env environment.Environment
	if c.envFile != "" {
		var err error
		if env, err = environment.ReadFile(c.envFile); err != nil {
			return env, fmt.Errorf("could not read the environment: %w", err)
		}
	}
	for _, v := range c.variables {
		env.Set(v.name, v.value)
	}
	return env, nil
}

// withSettings sets how a request is sent: as the app does before its user
// changes a setting, so that every machine does the same, apart from what the
// flags say.
func withSettings(r engine.Request, c choices) engine.Request {
	app := settings.Defaults()
	r.NoRedirects, r.Retries, r.Reuse, r.NoCookies = !app.FollowRedirects, app.Retries, app.ReuseConnections, !app.Cookies
	r.Timeout, r.SkipVerify = c.timeout, c.insecure
	return r
}
