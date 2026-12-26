package daemon

import (
	"path/filepath"
	"time"

	"github.com/rs/zerolog"

	"github.com/its-haze/aion-rpc/internal/aionapi"
	"github.com/its-haze/aion-rpc/internal/characters"
	"github.com/its-haze/aion-rpc/internal/config"
	"github.com/its-haze/aion-rpc/internal/discord"
	"github.com/its-haze/aion-rpc/internal/gamelog"
	"github.com/its-haze/aion-rpc/internal/process"
	"github.com/its-haze/aion-rpc/internal/state"
)

var _ Connector = (*discord.Client)(nil)

// Default cadences for the local process, log and IPC checks.
const (
	DefaultRetryInterval        = 3 * time.Second
	DefaultConnectPollInterval  = 5 * time.Second
	DefaultProcessPollInterval  = 5 * time.Second
	DefaultLogPollInterval      = time.Second
	DefaultPresencePollInterval = 3 * time.Second
)

// discordGate is a Gate that waits for Aion 2 and Discord to both be running
// before allowing a connect attempt. See ADR-0003.
type discordGate struct {
	checker ProcessChecker
	game    GameDetector
}

func (g *discordGate) Ready() (bool, error) {
	if !g.game.GameRunning() {
		return false, nil
	}
	return g.checker.IsRunning(discordProcessNames...)
}

// NewDiscordSupervisor builds the production Discord Connection Supervisor.
func NewDiscordSupervisor(client *discord.Client, checker ProcessChecker, game GameDetector) *DiscordSupervisor {
	return newDiscordSupervisor(client, checker, game, DefaultRetryInterval, DefaultConnectPollInterval, DefaultProcessPollInterval,
		WithGate(&discordGate{checker: checker, game: game}))
}

// Wire builds a fully connected Daemon from a config Store and logger. The
// GUI app and the headless launcher both call this so they run the same graph.
func Wire(store *config.Store, logger zerolog.Logger) (*Daemon, *characters.Service) {
	stateMgr := state.NewManager(logger)
	checker := process.NewChecker()

	charactersPath := ""
	if dir, err := config.GetConfigDir(); err == nil {
		charactersPath = filepath.Join(dir, characters.FileName)
	}
	chars := characters.New(characters.Options{
		Path: charactersPath,
		API:  aionapi.New(nil),
		Evidence: []characters.Evidence{
			characters.DefaultSettingsFiles(),
			characters.Portraits{Dir: characters.DefaultPortraitDir()},
		},
		Config: store,
		State:  stateMgr,
		Logger: logger,
	})

	game := NewGameSource(checker, gamelog.NewFollower(""), chars, stateMgr, logger, DefaultProcessPollInterval, DefaultLogPollInterval)
	client := discord.NewClient(store, logger)
	updater := discord.NewUpdater(client, store, logger)
	return New(NewDiscordSupervisor(client, checker, game), game, updater, stateMgr, logger, DefaultPresencePollInterval), chars
}
