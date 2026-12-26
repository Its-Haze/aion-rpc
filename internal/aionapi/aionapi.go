// Package aionapi reads public character profiles from the official Aion 2
// site. It sends a character name or id, and nothing about the user.
package aionapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/its-haze/aion-rpc/pkg/types"
)

const (
	searchURL   = "https://api-search.plaync.com/aion2global/search/v2/character"
	infoURL     = "https://aion2.plaync.com/api/character/info"
	portraitURL = "https://profileimg.plaync.com"

	timeout  = 15 * time.Second
	maxBody  = 4 << 20
	language = "en-US"
)

// ErrNotFound reports a character the site no longer has.
var ErrNotFound = errors.New("the character site has no such character")

// Doer is the HTTP client, faked in tests.
type Doer interface {
	Do(*http.Request) (*http.Response, error)
}

// Match is one search result.
type Match struct {
	// Key is "server:character", the same pair the game names its portrait
	// files after. It is what ties a lookup to the character being played.
	Key         string `json:"key"`
	CharacterID string `json:"character_id"`
	Region      string `json:"region"`
	ServerID    int    `json:"server_id"`
	Server      string `json:"server"`
	Name        string `json:"name"`
	Level       int    `json:"level"`
	Faction     string `json:"faction"`
	Portrait    string `json:"portrait"`
}

// Client talks to the character site.
type Client struct{ doer Doer }

// New builds a Client. A nil doer uses a real HTTP client.
func New(doer Doer) *Client {
	if doer == nil {
		doer = &http.Client{Timeout: timeout}
	}
	return &Client{doer: doer}
}

var tagRe = regexp.MustCompile(`<[^>]*>`)

// Search returns the characters in a region with exactly this name. The site
// also returns partial matches, which are never what was typed.
func (c *Client) Search(ctx context.Context, region, name string) ([]Match, error) {
	name = strings.TrimSpace(name)
	var body struct {
		List []struct {
			CharacterID     string `json:"characterId"`
			Name            string `json:"name"`
			Race            int    `json:"race"`
			Level           int    `json:"level"`
			ServerID        int    `json:"serverId"`
			ServerName      string `json:"serverName"`
			ProfileImageURL string `json:"profileImageUrl"`
			Region          string `json:"region"`
		} `json:"list"`
	}
	q := url.Values{
		"keyword": {name}, "region": {region}, "localeInfo": {language},
		"page": {"1"}, "size": {"30"},
	}
	if err := c.get(ctx, searchURL+"?"+q.Encode(), &body); err != nil {
		return nil, err
	}

	var out []Match
	for _, r := range body.List {
		plain := html.UnescapeString(tagRe.ReplaceAllString(r.Name, ""))
		if !strings.EqualFold(plain, name) {
			continue
		}
		id, err := url.QueryUnescape(strings.ReplaceAll(r.CharacterID, "+", "%2B"))
		if err != nil {
			continue
		}
		portrait := absolutePortrait(r.ProfileImageURL)
		out = append(out, Match{
			Key: keyFrom(portrait), CharacterID: id, Region: region,
			ServerID: r.ServerID, Server: r.ServerName, Name: plain,
			Level: r.Level, Faction: factionFor(r.Race), Portrait: portrait,
		})
	}
	return out, nil
}

// Profile fetches one character's public profile.
func (c *Client) Profile(ctx context.Context, region string, serverID int, characterID string) (types.Profile, error) {
	var body struct {
		Profile struct {
			CharacterName  string `json:"characterName"`
			ClassName      string `json:"className"`
			CharacterLevel int    `json:"characterLevel"`
			CombatPower    int    `json:"combatPower"`
			RegionName     string `json:"regionName"`
			TitleName      string `json:"titleName"`
			RaceID         int    `json:"raceId"`
			ServerName     string `json:"serverName"`
			ProfileImage   string `json:"profileImage"`
		} `json:"profile"`
		Stat struct {
			StatList []struct {
				Type  string  `json:"type"`
				Value float64 `json:"value"`
			} `json:"statList"`
		} `json:"stat"`
	}
	q := url.Values{
		"characterId": {characterID}, "serverId": {strconv.Itoa(serverID)},
		"region": {region}, "lang": {language},
	}
	if err := c.get(ctx, infoURL+"?"+q.Encode(), &body); err != nil {
		return types.Profile{}, err
	}
	p := body.Profile
	if p.CharacterName == "" {
		return types.Profile{}, errors.New("the character site answered without a profile")
	}

	out := types.Profile{
		Name: p.CharacterName, Server: p.ServerName, Class: p.ClassName,
		Faction: factionFor(p.RaceID), Level: p.CharacterLevel, CombatPower: p.CombatPower,
		Legion: p.RegionName, Title: p.TitleName, Portrait: absolutePortrait(p.ProfileImage),
	}
	for _, s := range body.Stat.StatList {
		if s.Type == "ItemLevel" {
			out.ItemLevel = int(s.Value)
		}
	}
	return out, nil
}

// get decodes one JSON answer. Errors never contain the address, because it
// carries the character's name and errors are logged.
func (c *Client) get(ctx context.Context, address string, into any) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return errors.New("could not build the character site request")
	}
	resp, err := c.doer.Do(req)
	if err != nil {
		var uerr *url.Error
		if errors.As(err, &uerr) {
			err = uerr.Err
		}
		return fmt.Errorf("could not reach the character site: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("the character site answered with status %d", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(into); err != nil {
		return errors.New("the character site sent an answer the app cannot read")
	}
	return nil
}

// absolutePortrait accepts only the site's own picture host, since the result
// is handed to Discord as is.
func absolutePortrait(path string) string {
	if strings.HasPrefix(path, "/") && !strings.HasPrefix(path, "//") {
		path = portraitURL + path
	}
	if !strings.HasPrefix(path, portraitURL+"/") {
		return ""
	}
	return path
}

// keyFrom reads the server and character numbers out of a portrait address.
func keyFrom(portrait string) string {
	u, err := url.Parse(portrait)
	if err != nil {
		return ""
	}
	server, character := u.Query().Get("gameServerKey"), u.Query().Get("charKey")
	if server == "" || character == "" {
		return ""
	}
	return server + ":" + character
}

func factionFor(race int) string {
	switch race {
	case 1:
		return types.FactionElyos
	case 2:
		return types.FactionAsmodian
	}
	return ""
}
