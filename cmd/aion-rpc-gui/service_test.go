package main

import (
	"testing"

	"github.com/its-haze/aion-rpc/internal/app"
	"github.com/its-haze/aion-rpc/internal/config"
)

func TestGUIService_SettingsRoundTrip(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	store := config.NewStore(config.DefaultConfig())
	svc := newGUIService(app.New(store, &fakePause{}))

	cfg := svc.GetSettings()
	cfg.Presence.ShowCharacterSelect = !cfg.Presence.ShowCharacterSelect
	cfg.Advanced.UpdateInterval = 2222
	want := cfg.Presence.ShowCharacterSelect

	if err := svc.ApplySettings(cfg); err != nil {
		t.Fatalf("ApplySettings: %v", err)
	}

	got := svc.GetSettings()
	if got.Presence.ShowCharacterSelect != want || got.Advanced.UpdateInterval != 2222 {
		t.Fatalf("round-trip mismatch: %+v", got)
	}
}

func TestGUIService_ApplyRejectsInvalid(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	svc := newGUIService(app.New(config.NewStore(config.DefaultConfig()), &fakePause{}))

	cfg := svc.GetSettings()
	cfg.DiscordAppID = ""

	if err := svc.ApplySettings(cfg); err == nil {
		t.Fatal("ApplySettings accepted an empty DiscordAppID")
	}
	if svc.GetSettings().DiscordAppID == "" {
		t.Fatal("rejected ApplySettings still mutated live settings")
	}
}

func TestGetPresets_OffersTheDefaultAndIsACopy(t *testing.T) {
	svc := &guiService{}
	got := svc.GetPresets()
	if got["Aion 2"] != config.DefaultConfig().DiscordAppID {
		t.Errorf("Aion 2 = %q, want the default application", got["Aion 2"])
	}
	if got["Nyerk 2"] == "" || got["Nyerk 2"] == got["Aion 2"] {
		t.Errorf("Nyerk 2 = %q, want an application of its own", got["Nyerk 2"])
	}
	delete(got, "Nyerk 2")
	if svc.GetPresets()["Nyerk 2"] == "" {
		t.Error("a caller could change the built-in list")
	}
}
