package app

import (
	"context"
	"errors"

	"github.com/its-haze/aion-rpc/internal/aionapi"
	"github.com/its-haze/aion-rpc/internal/characters"
)

// Characters is the character service. *characters.Service satisfies it.
type Characters interface {
	Snapshot() characters.Snapshot
	OnChange(func())
	Choose(key string) error
	Search(ctx context.Context, name string) ([]aionapi.Match, error)
	Add(ctx context.Context, m aionapi.Match) error
	Remove(key string) error
}

var errNoCharacters = errors.New("characters are unavailable")

// WithCharacters wires the character list and lookup.
func WithCharacters(c Characters) Option {
	return func(a *App) { a.characters = c }
}

// GetCharacters returns the saved characters and who is being played.
func (a *App) GetCharacters() characters.Snapshot {
	if a.characters == nil {
		return characters.Snapshot{}
	}
	return a.characters.Snapshot()
}

// RunCharacters calls fn with a fresh snapshot after every change until ctx is
// canceled. Changes that arrive together become one call.
func (a *App) RunCharacters(ctx context.Context, fn func(characters.Snapshot)) {
	if a.characters == nil {
		<-ctx.Done()
		return
	}
	changed := make(chan struct{}, 1)
	a.characters.OnChange(func() {
		select {
		case changed <- struct{}{}:
		default:
		}
	})
	for {
		select {
		case <-ctx.Done():
			return
		case <-changed:
			fn(a.characters.Snapshot())
		}
	}
}

// ChooseCharacter says by hand who is being played.
func (a *App) ChooseCharacter(key string) error {
	if a.characters == nil {
		return errNoCharacters
	}
	return a.characters.Choose(key)
}

// SearchCharacters looks a name up on the official character site.
func (a *App) SearchCharacters(ctx context.Context, name string) ([]aionapi.Match, error) {
	if a.characters == nil {
		return nil, errNoCharacters
	}
	return a.characters.Search(ctx, name)
}

// AddCharacter saves a search result.
func (a *App) AddCharacter(ctx context.Context, m aionapi.Match) error {
	if a.characters == nil {
		return errNoCharacters
	}
	return a.characters.Add(ctx, m)
}

// RemoveCharacter forgets a saved character.
func (a *App) RemoveCharacter(key string) error {
	if a.characters == nil {
		return errNoCharacters
	}
	return a.characters.Remove(key)
}
