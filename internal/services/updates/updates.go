// Package updates is the service that looks for a new version of the app,
// downloads it and restarts into it. The work is done by Wails' own updater, and
// each change is pushed to the frontend.
package updates

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/endpoint"

	"wayfare/internal/core/fetch"
	"wayfare/internal/core/updates"
)

// StatusEvent is pushed each time that the status changes.
const StatusEvent = "updates:status"

const (
	// firstCheck is how long after the start the app looks for a new version, so
	// that it does not slow the start.
	firstCheck = 5 * time.Second
	// nextCheck is how long it waits before it looks again, while it stays open.
	nextCheck = 24 * time.Hour
	// staged starts the name of the folder that the updater unpacks a version in,
	// beside the app.
	staged = "wails-update-"
)

// maxList is the most that is read of the list of releases, in bytes.
const maxList = 8 << 20

// These are variables so that a build made for a test can be given others
// (-ldflags -X).
var (
	// manifest is the file that names the newest full release. GitHub leads this
	// address there, never to a draft or a pre-release.
	manifest = "https://github.com/aquilox-hq/wayfare/releases/latest/download/" + updates.Manifest
	// releases is the list of the newest releases, in which a beta is found, as
	// no address leads to one. GitHub answers it 60 times an hour for a network.
	releases = "https://api.github.com/repos/aquilox-hq/wayfare/releases?per_page=20"
)

func init() {
	application.RegisterEvent[Status](StatusEvent)
}

// State is how far an update has come.
type State string

// The states of an update.
const (
	Idle           State = "idle" // Nothing has been looked for yet.
	Checking       State = "checking"
	Latest         State = "latest" // This is the newest version.
	Available      State = "available"
	Downloading    State = "downloading"
	Ready          State = "ready" // It is downloaded, and waits for a restart.
	CheckFailed    State = "checkFailed"
	DownloadFailed State = "downloadFailed"
)

// Status is how an update is now.
type Status struct {
	State State `json:"state"`
	// Obstacle is why the app cannot replace itself, or empty if it can.
	Obstacle updates.Obstacle `json:"obstacle"`
	// Version is the new one, such as 1.2.0, or empty if none is known.
	Version string `json:"version"`
	// Notes are its release notes, in Markdown, or empty if it came with none.
	Notes string `json:"notes"`
	// Published is when it was released, in Unix milliseconds, or 0 if that is not known.
	Published int64 `json:"published"`
	// Percent is how much of it is downloaded, from 0 to 100.
	Percent int `json:"percent"`
	// Problem is why the check or the download failed.
	Problem string `json:"problem"`
}

// UpdateService looks for a new version, downloads it and restarts into it.
type UpdateService struct {
	// automatic says whether the user wants the app to look by itself.
	automatic func() bool
	// channel is which versions the user wants to be offered.
	channel func() updates.Channel
	// obstacle finds what stops the app from replacing itself.
	obstacle func() (updates.Obstacle, error)
	version  string // It is empty if the app was not built for a release.
	updater  *updater.Updater
	source   *source
	emit     func(Status)
	checking sync.Mutex // One check at a time.

	mu         sync.Mutex // It guards what follows.
	status     Status
	cancel     context.CancelFunc // It stops the download, if there is one.
	downloaded chan struct{}      // It is closed when that download has ended.
	restarting bool
}

// New makes the service. tag is that of the release that the app was built for, or
// empty. automatic says whether to look for a new version as the app starts, and once
// a day, and channel which versions to offer. Both are asked at each check, as the
// user can change them.
func New(tag string, automatic func() bool, channel func() updates.Channel) *UpdateService {
	return &UpdateService{
		automatic: automatic,
		channel:   channel,
		obstacle:  func() (updates.Obstacle, error) { return updates.Find(tag != "") },
		version:   strings.TrimPrefix(tag, "v"),
		status:    Status{State: Idle},
		emit:      func(s Status) { application.Get().Event.Emit(StatusEvent, s) },
	}
}

// ServiceStartup sets up the updater, and starts to look for new versions.
func (s *UpdateService) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	app := application.Get()
	if err := s.setUp(app.Updater, manifest, releases, updates.PublicKey); err != nil {
		return err
	}
	if s.updater == nil {
		return nil
	}
	app.Event.On(updater.EventDownloadProgress, func(e *application.CustomEvent) {
		if progress, ok := e.Data.(updater.Progress); ok {
			s.progress(progress)
		}
	})
	go s.watch(ctx)
	return nil
}

// setUp gives the updater its source and the key, unless this copy of the app
// gets its updates in another way, or not at all.
func (s *UpdateService) setUp(u *updater.Updater, manifest, releases string, key []byte) error {
	obstacle, err := s.obstacle()
	if err != nil {
		return err
	}
	s.status.Obstacle = obstacle
	if obstacle == updates.NotRelease || obstacle == updates.Flatpak {
		return nil
	}
	provider, err := readFrom(manifest)
	if err != nil {
		return err
	}
	s.source = &source{Provider: provider, releases: releases, channel: s.channel}
	if err := u.Init(updater.Config{
		CurrentVersion: s.version,
		Providers:      []updater.Provider{s.source},
		PublicKey:      key,
		Window:         updater.WindowNone,
	}); err != nil {
		return err
	}
	s.updater = u
	return nil
}

// watch looks for a new version soon after the start, and then once a day.
func (s *UpdateService) watch(ctx context.Context) {
	timer := time.NewTimer(firstCheck)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if s.automatic() {
				s.check(ctx, false)
			}
			timer.Reset(nextCheck)
		}
	}
}

// Status is how an update is now. It asks nothing of the network.
func (s *UpdateService) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

// Check looks for a new version at once, also if the user does not want the app
// to look by itself. It leaves a version that is being downloaded, or waits for a
// restart, as it is.
func (s *UpdateService) Check(ctx context.Context) {
	if s.updater == nil || s.busy() {
		return
	}
	s.change(func(status *Status) { status.State, status.Problem = Checking, "" })
	s.check(ctx, true)
}

// busy says whether a new version is being downloaded or waits for a restart.
func (s *UpdateService) busy() bool {
	state := s.Status().State
	return state == Downloading || state == Ready
}

// check asks for the newest version. If the user did not ask for it, a failure is
// not shown, as the app may only be offline.
func (s *UpdateService) check(ctx context.Context, asked bool) {
	s.checking.Lock()
	defer s.checking.Unlock()
	if s.busy() {
		return
	}
	release, err := s.updater.Check(ctx)
	obstacle, obstacleErr := s.obstacle()
	s.change(func(status *Status) {
		if status.State == Downloading || status.State == Ready {
			return // The user started a download meanwhile.
		}
		if obstacleErr == nil {
			status.Obstacle = obstacle
		}
		switch {
		case err != nil && asked:
			status.State, status.Problem = CheckFailed, reason(s.source.failure)
		case err != nil:
		case release == nil:
			status.State, status.Version, status.Problem = Latest, "", ""
			status.Notes, status.Published = "", 0
		default:
			status.State, status.Version, status.Problem = Available, release.Version, ""
			status.Notes, status.Published = release.Notes, 0
			if !release.PublishedAt.IsZero() {
				status.Published = release.PublishedAt.UnixMilli()
			}
		}
	})
}

// Download gets the new version, checks its signature and unpacks it. It returns
// when it has ended; the status says how.
func (s *UpdateService) Download() {
	s.mu.Lock()
	can := s.status.Obstacle == "" && (s.status.State == Available || s.status.State == DownloadFailed)
	if !can {
		s.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ended := make(chan struct{})
	defer close(ended)
	s.cancel, s.downloaded = cancel, ended
	s.status.State, s.status.Percent, s.status.Problem = Downloading, 0, ""
	s.emit(s.status)
	s.mu.Unlock()

	s.source.arrived = false
	err := s.updater.DownloadAndInstall(ctx)
	s.change(func(status *Status) {
		s.cancel = nil
		switch {
		case err == nil:
			status.State, status.Percent = Ready, 100
		case ctx.Err() != nil:
			status.State = Available
		case s.source.arrived:
			status.State, status.Problem = DownloadFailed, "the file is damaged or not signed by Wayfare, so it was not installed"
		default:
			status.State, status.Problem = DownloadFailed, reason(err)
		}
	})
}

// Cancel stops the download, if there is one.
func (s *UpdateService) Cancel() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
}

// Restart quits the app, puts the downloaded version in its place and opens it.
func (s *UpdateService) Restart(ctx context.Context) error {
	if s.Status().State != Ready {
		return errors.New("no update has been downloaded")
	}
	s.setRestarting(true)
	if err := s.updater.Restart(ctx); err != nil {
		s.setRestarting(false)
		return fmt.Errorf("start the update: %w", err)
	}
	return nil
}

func (s *UpdateService) setRestarting(restarting bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.restarting = restarting
}

// ServiceShutdown stops a download, and deletes a version that was downloaded but
// not restarted into, as it would stay beside the app. One that is being
// installed belongs to the updater.
func (s *UpdateService) ServiceShutdown() error {
	s.Cancel()
	s.mu.Lock()
	ended, restarting := s.downloaded, s.restarting
	s.mu.Unlock()
	if ended != nil {
		<-ended
	}
	if restarting || s.updater == nil {
		return nil
	}
	folder := filepath.Dir(s.updater.DownloadedPath())
	if !strings.HasPrefix(filepath.Base(folder), staged) {
		return nil
	}
	return os.RemoveAll(folder)
}

// progress shows how much is downloaded, each time that the percentage changes.
func (s *UpdateService) progress(p updater.Progress) {
	if p.Total <= 0 {
		return
	}
	percent := int(min(100, p.Written*100/p.Total))
	s.change(func(status *Status) {
		// The last of the progress can come after the download has ended.
		if status.State == Downloading {
			status.Percent = percent
		}
	})
}

// change changes the status and pushes it, if it is another one. The lock is held
// until it is pushed, so that the frontend gets the changes in order.
func (s *UpdateService) change(edit func(*Status)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	before := s.status
	edit(&s.status)
	if s.status != before {
		s.emit(s.status)
	}
}

// readFrom reads versions from the manifest at an address.
func readFrom(manifest string) (*endpoint.Provider, error) {
	return endpoint.New(endpoint.Config{URL: manifest, HTTPClient: fetch.Client(fetch.MaxSilence)})
}

// source is where versions come from: the newest full release, or on the beta
// channel the newest of the list of releases. It keeps what the updater does not tell:
// the error of a failed check as it was, and whether a file arrived whole, so
// that what failed after it was its signature or its content.
type source struct {
	updater.Provider // It reads the newest full release, and downloads any version.
	releases         string
	channel          func() updates.Channel
	failure          error
	arrived          bool
}

func (s *source) Check(ctx context.Context, req updater.CheckRequest) (*updater.Release, error) {
	release, err := s.newest(ctx, req)
	s.failure = err
	return release, err
}

// newest is the newest version of the user's channel, or nil if the app is not
// older.
func (s *source) newest(ctx context.Context, req updater.CheckRequest) (*updater.Release, error) {
	if s.channel() != updates.Beta {
		return s.Provider.Check(ctx, req)
	}
	list, err := fetch.Get(ctx, s.releases, maxList)
	if errors.Is(err, fetch.ErrNotThere) {
		// It is most likely GitHub's limit, which other apps on the network use up too.
		return nil, errors.New("GitHub did not give the list of versions. Try again in an hour")
	}
	if err != nil {
		return nil, err
	}
	address, err := updates.Newest(list)
	if err != nil || address == "" {
		return nil, err
	}
	provider, err := readFrom(address)
	if err != nil {
		return nil, err
	}
	return provider.Check(ctx, req)
}

func (s *source) Download(ctx context.Context, r *updater.Release, to io.Writer, progress func(written, total int64)) error {
	err := s.Provider.Download(ctx, r, to, progress)
	s.arrived = err == nil
	return err
}

// reason says what went wrong without the address, which is long and does not
// help the user.
func reason(err error) string {
	var request *url.Error
	if errors.As(err, &request) {
		return "could not reach GitHub: " + request.Err.Error()
	}
	return err.Error()
}
