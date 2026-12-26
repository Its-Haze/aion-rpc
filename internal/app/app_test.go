package app

import (
	"context"
	"errors"
	"testing"

	"github.com/its-haze/aion-rpc/internal/config"
	"github.com/its-haze/aion-rpc/internal/version"
)

// fakePauser records the last SetPaused value and reports it from IsPaused.
type fakePauser struct{ paused bool }

func (f *fakePauser) SetPaused(p bool) { f.paused = p }
func (f *fakePauser) IsPaused() bool   { return f.paused }

// fakeUpdater is a scripted AppUpdater.
type fakeUpdater struct {
	current     UpdateStatus
	checkErr    error
	downloadErr error
	restartErr  error
	changelog   string
	ran         bool
	onChange    func(UpdateStatus)
}

func (f *fakeUpdater) Run(ctx context.Context) {
	f.ran = true
	<-ctx.Done()
}
func (f *fakeUpdater) OnChange(fn func(UpdateStatus)) { f.onChange = fn }
func (f *fakeUpdater) Current() UpdateStatus          { return f.current }
func (f *fakeUpdater) Check(context.Context) (UpdateStatus, error) {
	return f.current, f.checkErr
}
func (f *fakeUpdater) Download(context.Context) error   { return f.downloadErr }
func (f *fakeUpdater) Restart(context.Context) error    { return f.restartErr }
func (f *fakeUpdater) Changelog(context.Context) string { return f.changelog }

func TestApp_GetVersion_DevPlaceholderWithoutInjection(t *testing.T) {
	a := New(config.NewStore(config.DefaultConfig()), &fakePauser{})
	if got := a.GetVersion(); got != version.DevPlaceholder {
		t.Fatalf("GetVersion() = %q, want %q", got, version.DevPlaceholder)
	}
}

func TestApp_UpdateMethods_NilUpdaterDegradeGracefully(t *testing.T) {
	a := New(config.NewStore(config.DefaultConfig()), &fakePauser{})

	if got := a.GetUpdateStatus(); got.Available {
		t.Fatalf("GetUpdateStatus() = %+v, want empty", got)
	}
	if _, err := a.CheckForUpdates(context.Background()); err != nil {
		t.Fatalf("CheckForUpdates without an updater errored: %v", err)
	}
	if err := a.RetryUpdate(context.Background()); err == nil {
		t.Fatal("RetryUpdate without an updater should error")
	}
	if err := a.RestartForUpdate(context.Background()); err == nil {
		t.Fatal("RestartForUpdate without an updater should error")
	}
	if got := a.GetChangelog(context.Background()); got != "changelog unavailable" {
		t.Fatalf("GetChangelog() = %q, want the fallback", got)
	}
}

func TestApp_UpdateMethods_DelegateToUpdater(t *testing.T) {
	u := &fakeUpdater{
		current:   UpdateStatus{Available: true, Version: "2.0.0"},
		changelog: "## notes",
	}
	a := New(config.NewStore(config.DefaultConfig()), &fakePauser{}, WithUpdater(u))

	if got := a.GetUpdateStatus(); got != u.current {
		t.Fatalf("GetUpdateStatus() = %+v, want %+v", got, u.current)
	}
	if got, err := a.CheckForUpdates(context.Background()); err != nil || got != u.current {
		t.Fatalf("CheckForUpdates() = (%+v, %v), want (%+v, nil)", got, err, u.current)
	}
	if got := a.GetChangelog(context.Background()); got != "## notes" {
		t.Fatalf("GetChangelog() = %q, want %q", got, "## notes")
	}

	u.downloadErr = errors.New("boom")
	if err := a.RetryUpdate(context.Background()); err == nil {
		t.Fatal("RetryUpdate did not propagate the updater's error")
	}
	u.downloadErr = nil
	if err := a.RetryUpdate(context.Background()); err != nil {
		t.Fatalf("RetryUpdate: %v", err)
	}
	if err := a.RestartForUpdate(context.Background()); err != nil {
		t.Fatalf("RestartForUpdate: %v", err)
	}

	var seen UpdateStatus
	a.OnUpdateChange(func(s UpdateStatus) { seen = s })
	u.onChange(UpdateStatus{Available: true, Version: "3.0.0"})
	if seen.Version != "3.0.0" {
		t.Fatalf("OnUpdateChange did not wire through to the updater: %+v", seen)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.RunUpdates(ctx); close(done) }()
	cancel()
	<-done
	if !u.ran {
		t.Fatal("RunUpdates did not call the updater's Run")
	}
}

func TestApp_ApplySettingsPersistsAndGetReflects(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	store := config.NewStore(config.DefaultConfig())
	a := New(store, &fakePauser{})

	cfg := a.GetSettings()
	cfg.Display.Privacy = config.PrivacyDiscreet
	cfg.Advanced.UpdateInterval = 2500

	if err := a.ApplySettings(cfg); err != nil {
		t.Fatalf("ApplySettings failed: %v", err)
	}

	got := a.GetSettings()
	if got.Display.Privacy != config.PrivacyDiscreet || got.Advanced.UpdateInterval != 2500 {
		t.Fatalf("GetSettings did not reflect the change: %+v", got)
	}
}

func TestApp_ApplySettingsRejectsInvalid(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	a := New(config.NewStore(config.DefaultConfig()), &fakePauser{})

	cfg := a.GetSettings()
	cfg.DiscordAppID = ""

	if err := a.ApplySettings(cfg); err == nil {
		t.Fatal("ApplySettings accepted an empty DiscordAppID")
	}
	if a.GetSettings().DiscordAppID == "" {
		t.Fatal("rejected ApplySettings still mutated live settings")
	}
}

func TestApp_GetConfigBounds_MatchesConfigPackage(t *testing.T) {
	a := New(config.NewStore(config.DefaultConfig()), &fakePauser{})

	want := ConfigBounds{
		UpdateIntervalMin: config.MinUpdateInterval,
		UpdateIntervalMax: config.MaxUpdateInterval,
	}
	if got := a.GetConfigBounds(); got != want {
		t.Errorf("GetConfigBounds() = %+v, want %+v", got, want)
	}
}

func TestApp_GetDefaultConfig_MatchesConfigDefault(t *testing.T) {
	a := New(config.NewStore(config.DefaultConfig()), &fakePauser{})
	got := a.GetDefaultConfig()
	want := *config.DefaultConfig()
	if got.DiscordAppID != want.DiscordAppID || got.Display != want.Display {
		t.Fatalf("GetDefaultConfig() = %+v, want %+v", got, want)
	}
}

type fakeAppLookup struct {
	name string
	err  error
}

func (f *fakeAppLookup) Name(context.Context, string) (string, error) { return f.name, f.err }

func TestApp_GetApplicationName_NilLookupErrors(t *testing.T) {
	a := New(config.NewStore(config.DefaultConfig()), &fakePauser{})
	if _, err := a.GetApplicationName(context.Background(), "123"); err == nil {
		t.Fatal("GetApplicationName without WithAppNameLookup should error")
	}
}

func TestApp_GetApplicationName_DelegatesToLookup(t *testing.T) {
	a := New(config.NewStore(config.DefaultConfig()), &fakePauser{},
		WithAppNameLookup(&fakeAppLookup{name: "Jungle diff"}))

	got, err := a.GetApplicationName(context.Background(), "123")
	if err != nil {
		t.Fatalf("GetApplicationName: %v", err)
	}
	if got != "Jungle diff" {
		t.Errorf("GetApplicationName() = %q, want %q", got, "Jungle diff")
	}
}

func TestApp_GetApplicationName_PropagatesLookupError(t *testing.T) {
	a := New(config.NewStore(config.DefaultConfig()), &fakePauser{},
		WithAppNameLookup(&fakeAppLookup{err: errors.New("not found")}))

	if _, err := a.GetApplicationName(context.Background(), "bogus"); err == nil {
		t.Fatal("GetApplicationName did not propagate the lookup error")
	}
}

func TestApp_PauseDelegatesToPauser(t *testing.T) {
	p := &fakePauser{}
	a := New(config.NewStore(config.DefaultConfig()), p)

	if a.IsPaused() {
		t.Fatal("expected unpaused initially")
	}
	a.SetPaused(true)
	if !p.paused || !a.IsPaused() {
		t.Fatal("SetPaused(true) did not reach the pauser")
	}
	a.SetPaused(false)
	if p.paused || a.IsPaused() {
		t.Fatal("SetPaused(false) did not reach the pauser")
	}
}
