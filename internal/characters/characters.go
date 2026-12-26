// Package characters knows which characters the user added, works out which
// one is being played, and keeps their public profiles fresh.
package characters

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"

	"github.com/its-haze/aion-rpc/internal/aionapi"
	"github.com/its-haze/aion-rpc/internal/config"
	"github.com/its-haze/aion-rpc/internal/state"
	"github.com/its-haze/aion-rpc/pkg/types"
)

const (
	// FileName sits next to the config file. Profiles change on their own, so
	// they stay out of the settings the user edits.
	FileName = "characters.json"

	refreshEvery = 30 * time.Minute
	// meetEvery spaces out attempts to add a new character by itself.
	meetEvery = 5 * time.Minute
	// askAfter is how long the files get to show who was picked before the app
	// asks. Detection keeps trying after that, up to giveUpAfter.
	askAfter    = 10 * time.Second
	giveUpAfter = 3 * time.Minute
)

// ErrLookupOff reports that the user turned the character lookup off.
var ErrLookupOff = errors.New("character lookup is turned off")

// Character is one the user added.
type Character struct {
	Key         string        `json:"key"` // "server:character"
	CharacterID string        `json:"character_id"`
	Region      string        `json:"region"`
	ServerID    int           `json:"server_id"`
	Profile     types.Profile `json:"profile"`
	UpdatedAt   time.Time     `json:"updated_at"`
	PlayedAt    time.Time     `json:"played_at"`
}

// API is the profile site. *aionapi.Client satisfies it.
type API interface {
	Search(ctx context.Context, region, name string) ([]aionapi.Match, error)
	Profile(ctx context.Context, region string, serverID int, characterID string) (types.Profile, error)
}

// Options configures a Service.
type Options struct {
	Path     string // where characters are saved; empty keeps them in memory
	API      API
	Evidence []Evidence // the first one with an answer counts
	Config   *config.Store
	State    *state.Manager
	Logger   zerolog.Logger
	Now      func() time.Time
}

// Service is safe for concurrent use.
type Service struct {
	opts   Options
	logger zerolog.Logger

	mu      sync.Mutex
	list    []Character
	removed []string // keys the user took out, which are never added back unasked
	answer  answer   // the last pick that was settled

	picking  bool      // a character is in play
	pickedAt time.Time // from the game's log
	noticed  time.Time // when the app saw it, which can be much later
	current  string    // key of who is being played, empty until known
	stranger string    // key the files point at but the user has not added
	assumed  bool      // current is only the last one played, not proven
	switched bool      // changed while playing, so it is not the last one
	chosen   bool      // the user said who it is, so the files no longer decide
	level    int       // level reached since the pick, from the log

	refreshed map[string]time.Time // last attempt per character, also when it failed
	met       map[string]time.Time // last attempt to add one by itself
	onChange  func()
}

// New builds a Service and reads the saved characters. An unreadable file
// starts an empty list rather than stopping the app.
func New(opts Options) *Service {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	s := &Service{
		opts:      opts,
		logger:    opts.Logger.With().Str("component", "characters").Logger(),
		refreshed: map[string]time.Time{},
		met:       map[string]time.Time{},
	}
	if err := s.load(); err != nil {
		s.logger.Warn().Msg("Could not read the saved characters")
	}
	return s
}

// OnChange registers the callback fired when the list, the current character
// or the need to ask changes. It must not call back into the Service.
func (s *Service) OnChange(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onChange = fn
}

// Snapshot is what the GUI and the tray show.
type Snapshot struct {
	Characters []Character `json:"characters"`
	Current    string      `json:"current"`
	// Playing is true while a character is in the world, known or not.
	Playing bool `json:"playing"`
	// Asking is true when a character is in play and the app cannot tell which.
	Asking bool `json:"asking"`
	// Assumed is true when Current is only the one played last.
	Assumed bool `json:"assumed"`
	// Stranger is true when it is one the user has not added yet.
	Stranger bool `json:"stranger"`
}

// Snapshot returns the current view, last played first.
func (s *Service) Snapshot() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := slices.Clone(s.list)
	slices.SortStableFunc(list, func(a, b Character) int { return b.PlayedAt.Compare(a.PlayedAt) })
	return Snapshot{
		Characters: list,
		Current:    s.current,
		Playing:    s.picking,
		Asking:     s.asking(),
		Assumed:    s.assumed,
		Stranger:   s.stranger != "",
	}
}

func (s *Service) asking() bool {
	if !s.picking || s.current != "" {
		return false
	}
	return s.stranger != "" || s.opts.Now().Sub(s.noticed) >= askAfter
}

// Picked starts over for a character that just entered the world. The old one
// is dropped first, so its details never show on the new one.
func (s *Service) Picked(at time.Time, switched bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reset()
	s.picking, s.pickedAt, s.noticed = true, at, s.opts.Now()
	s.switched = switched
	s.identify()
	s.publish()
}

// Left clears the character when the player is back at the character list or
// the game has closed.
func (s *Service) Left() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.picking {
		return
	}
	s.reset()
	s.publish()
}

func (s *Service) reset() {
	s.picking, s.chosen, s.assumed, s.switched = false, false, false, false
	s.current, s.stranger = "", ""
	s.level = 0
}

// SetLevel records a level-up from the log, ahead of the site noticing it.
func (s *Service) SetLevel(level int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.level == level {
		return
	}
	s.level = level
	s.publish()
}

// Choose sets who is being played by hand.
func (s *Service) Choose(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.find(key) < 0 {
		return errors.New("that character is not in your list")
	}
	if !s.picking {
		return errors.New("no character is in the game right now")
	}
	s.chosen, s.stranger = true, ""
	s.play(key)
	s.publish()
	return nil
}

// Tick runs the work that needs no new event: another look at the files, and
// a refresh of the current profile. It blocks for as long as the site takes.
func (s *Service) Tick(ctx context.Context) {
	s.mu.Lock()
	wasAsking := s.asking()
	before, stranger, assumed := s.current, s.stranger, s.assumed
	s.identify()
	if s.current != before || s.stranger != stranger || s.assumed != assumed || s.asking() != wasAsking || s.justAsked() {
		s.publish()
	}
	due := s.dueForRefresh()
	newcomer := s.dueToMeet()
	s.mu.Unlock()

	if due != nil {
		s.refresh(ctx, *due)
	}
	if newcomer != "" {
		s.meet(ctx, newcomer)
	}
}

// dueToMeet returns the key of a new character the app can add by itself, or
// "". Callers hold the lock.
func (s *Service) dueToMeet() string {
	if s.stranger == "" || !s.opts.Config.Load().Characters.Lookup {
		return ""
	}
	now := s.opts.Now()
	if slices.ContainsFunc(s.removed, func(k string) bool { return same(k, s.stranger) }) || now.Sub(s.met[s.stranger]) < meetEvery {
		return ""
	}
	s.met[s.stranger] = now
	return s.stranger
}

// meet adds a new character by its number, so there is no name to mix up. The
// site wants the server too, and a character that moved is not on its first.
func (s *Service) meet(ctx context.Context, key string) {
	server, number, _ := strings.Cut(key, ":")
	first, err := strconv.Atoi(server)
	if err != nil {
		return
	}
	servers := []int{first}
	s.mu.Lock()
	for _, c := range s.list {
		if !slices.Contains(servers, c.ServerID) {
			servers = append(servers, c.ServerID)
		}
	}
	s.mu.Unlock()

	for _, id := range servers {
		err = s.Add(ctx, aionapi.Match{
			Key: strconv.Itoa(id) + ":" + number, CharacterID: number, ServerID: id,
			Region: s.opts.Config.Load().Characters.Region,
		})
		if err == nil {
			s.logger.Info().Msg("Added the new character")
			return
		}
	}
	s.logger.Info().Err(err).Msg("Could not add the new character, trying again later")
}

// justAsked is true on the first tick after the wait ran out, since nothing
// else changes at that moment.
func (s *Service) justAsked() bool {
	waited := s.opts.Now().Sub(s.noticed)
	return s.asking() && waited < askAfter+5*time.Second
}

// identify looks for proof of who was picked. Callers hold the lock.
func (s *Service) identify() {
	if !s.picking || s.chosen || s.opts.Now().Sub(s.noticed) > giveUpAfter {
		return
	}
	if (s.current != "" && !s.assumed) || s.stranger != "" {
		return
	}
	if s.answer.PickedAt.Equal(s.pickedAt) && s.find(s.answer.Key) >= 0 {
		s.found(s.answer.Key)
		return
	}
	for _, e := range s.opts.Evidence {
		if key, ok := e.Identify(s.pickedAt); ok {
			s.found(key)
			return
		}
	}
	if !s.switched && s.current == "" {
		s.assume()
	}
}

// assume shows the character played last, until proof or the user says
// otherwise. It is not saved as an answer. Callers hold the lock.
func (s *Service) assume() {
	last := -1
	for i, c := range s.list {
		if !c.PlayedAt.IsZero() && (last < 0 || c.PlayedAt.After(s.list[last].PlayedAt)) {
			last = i
		}
	}
	if last >= 0 {
		s.current, s.assumed = s.list[last].Key, true
	}
}

func (s *Service) found(key string) {
	i := s.find(key)
	if i < 0 {
		s.current, s.assumed, s.stranger = "", false, key
		return
	}
	key = s.list[i].Key
	s.stranger = ""
	if s.current != key || s.assumed {
		s.play(key)
	}
}

func (s *Service) play(key string) {
	s.current, s.assumed = key, false
	s.answer = answer{PickedAt: s.pickedAt, Key: key}
	s.list[s.find(key)].PlayedAt = s.opts.Now()
	s.save()
}

// publish pushes the current character to the state. Callers hold the lock.
func (s *Service) publish() {
	var profile types.Profile
	if i := s.find(s.current); i >= 0 {
		profile = s.list[i].Profile
		profile.Level = max(profile.Level, s.level)
	}
	s.opts.State.Apply(func(st *state.State) { st.Character = profile })
	if s.onChange != nil {
		s.onChange()
	}
}

func (s *Service) find(key string) int {
	if key == "" {
		return -1
	}
	return slices.IndexFunc(s.list, func(c Character) bool { return same(c.Key, key) })
}

// same compares character numbers only. They are unique across servers, and a
// character that moved to another server keeps its number.
func same(a, b string) bool {
	_, a, _ = strings.Cut(a, ":")
	_, b, _ = strings.Cut(b, ":")
	return a == b
}

func (s *Service) dueForRefresh() *Character {
	i := s.find(s.current)
	if i < 0 || !s.opts.Config.Load().Characters.Lookup {
		return nil
	}
	c := s.list[i]
	now := s.opts.Now()
	if now.Sub(c.UpdatedAt) < refreshEvery || now.Sub(s.refreshed[c.Key]) < refreshEvery {
		return nil
	}
	s.refreshed[c.Key] = now
	return &c
}

// refresh fetches one profile. A failure keeps the last good one.
func (s *Service) refresh(ctx context.Context, c Character) {
	profile, err := s.opts.API.Profile(ctx, c.Region, c.ServerID, c.CharacterID)
	if err != nil {
		s.logger.Info().Err(err).Msg("Could not refresh the character profile, keeping the last one")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if i := s.find(c.Key); i >= 0 {
		s.list[i].Profile, s.list[i].UpdatedAt = profile, s.opts.Now()
		s.save()
		s.publish()
	}
}

// Search looks a name up on the character site.
func (s *Service) Search(ctx context.Context, name string) ([]aionapi.Match, error) {
	cfg := s.opts.Config.Load().Characters
	if !cfg.Lookup {
		return nil, ErrLookupOff
	}
	return s.opts.API.Search(ctx, cfg.Region, name)
}

// Add saves a search result with its full profile. Adding one twice refreshes
// it, and adding the one being played shows it at once.
func (s *Service) Add(ctx context.Context, m aionapi.Match) error {
	if !s.opts.Config.Load().Characters.Lookup {
		return ErrLookupOff
	}
	if m.Key == "" || m.CharacterID == "" {
		return errors.New("the character site did not say which character this is")
	}
	profile, err := s.opts.API.Profile(ctx, m.Region, m.ServerID, m.CharacterID)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	c := Character{
		Key: m.Key, CharacterID: m.CharacterID, Region: m.Region, ServerID: m.ServerID,
		Profile: profile, UpdatedAt: s.opts.Now(),
	}
	if i := s.find(m.Key); i >= 0 {
		c.PlayedAt = s.list[i].PlayedAt
		if s.current == s.list[i].Key {
			s.current = m.Key
		}
		s.list[i] = c
	} else {
		s.list = append(s.list, c)
	}
	s.removed = slices.DeleteFunc(s.removed, func(k string) bool { return same(k, m.Key) })
	if s.picking && s.stranger != "" && same(s.stranger, m.Key) {
		s.found(m.Key)
	}
	err = s.save()
	s.publish()
	return err
}

// Remove forgets a character.
func (s *Service) Remove(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.find(key)
	if i < 0 {
		return nil
	}
	s.list = slices.Delete(s.list, i, i+1)
	s.removed = append(s.removed, key)
	if s.current == key {
		// Not assuming another one in its place.
		s.current, s.assumed, s.switched = "", false, true
	}
	err := s.save()
	s.publish()
	return err
}

func (s *Service) load() error {
	if s.opts.Path == "" {
		return nil
	}
	raw, err := os.ReadFile(s.opts.Path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	// Builds from before removals were remembered wrote a bare list.
	if json.Unmarshal(raw, &s.list) == nil {
		return nil
	}
	var f file
	if err := json.Unmarshal(raw, &f); err != nil {
		return err
	}
	s.list, s.removed, s.answer = f.Characters, f.Removed, f.Answer
	return nil
}

type file struct {
	Characters []Character `json:"characters"`
	Removed    []string    `json:"removed,omitempty"`
	Answer     answer      `json:"answer"`
}

// answer is who a pick turned out to be. Saved, so restarting the app in the
// middle of a session does not lose it.
type answer struct {
	PickedAt time.Time `json:"picked_at"`
	Key      string    `json:"key"`
}

// save writes through a temporary file, so a crash cannot leave half a list.
func (s *Service) save() error {
	if s.opts.Path == "" {
		return nil
	}
	err := func() error {
		if err := os.MkdirAll(filepath.Dir(s.opts.Path), 0o755); err != nil {
			return err
		}
		raw, err := json.MarshalIndent(file{s.list, s.removed, s.answer}, "", "  ")
		if err != nil {
			return err
		}
		tmp := s.opts.Path + ".tmp"
		if err := os.WriteFile(tmp, raw, 0o600); err != nil {
			return err
		}
		return os.Rename(tmp, s.opts.Path)
	}()
	if err != nil {
		s.logger.Warn().Msg("Could not save the characters")
		return fmt.Errorf("could not save your characters: %w", err)
	}
	return nil
}
