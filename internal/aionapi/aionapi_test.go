package aionapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/its-haze/aion-rpc/pkg/types"
)

type fakeDoer struct {
	status int
	body   string
	err    error
	got    *http.Request
}

func (f *fakeDoer) Do(r *http.Request) (*http.Response, error) {
	f.got = r
	if f.err != nil {
		return nil, f.err
	}
	return &http.Response{StatusCode: f.status, Body: io.NopCloser(strings.NewReader(f.body)), Header: http.Header{}}, nil
}

const searchBody = `{"list":[
 {"characterId":"AbC-_1%3D","name":"<strong>Sample</strong>","race":2,"level":45,"serverId":2301,"serverName":"Siel","profileImageUrl":"/game_profile_images/aion2global/images?gameServerKey=2301&charKey=111","region":"eu"},
 {"characterId":"zzz","name":"<strong>Sample</strong>two","race":1,"level":3,"serverId":1301,"serverName":"Ariel","profileImageUrl":"/x?gameServerKey=1301&charKey=222","region":"eu"}]}`

func TestSearch_KeepsOnlyTheExactName(t *testing.T) {
	f := &fakeDoer{status: 200, body: searchBody}
	got, err := New(f).Search(context.Background(), "eu", " sample ")
	if err != nil || len(got) != 1 {
		t.Fatalf("Search = %+v, %v", got, err)
	}
	want := Match{
		Key: "2301:111", CharacterID: "AbC-_1=", Region: "eu", ServerID: 2301, Server: "Siel",
		Name: "Sample", Level: 45, Faction: types.FactionAsmodian,
		Portrait: portraitURL + "/game_profile_images/aion2global/images?gameServerKey=2301&charKey=111",
	}
	if got[0] != want {
		t.Errorf("got  %+v\nwant %+v", got[0], want)
	}
	if q := f.got.URL.Query(); q.Get("keyword") != "sample" || q.Get("region") != "eu" {
		t.Errorf("query = %v", q)
	}
}

func TestProfile(t *testing.T) {
	f := &fakeDoer{status: 200, body: `{"profile":{"characterName":"Sample","className":"Templar","characterLevel":45,"combatPower":78621,"regionName":"Legion","titleName":"Little Brat","raceId":1,"serverName":"Siel","profileImage":"https://profileimg.plaync.com/a?charKey=1"},"stat":{"statList":[{"type":"STR","value":33},{"type":"ItemLevel","value":1557}]}}`}
	got, err := New(f).Profile(context.Background(), "eu", 1301, "AbC=")
	want := types.Profile{Name: "Sample", Server: "Siel", Class: "Templar", Faction: types.FactionElyos, Level: 45, CombatPower: 78621, ItemLevel: 1557, Legion: "Legion", Title: "Little Brat", Portrait: "https://profileimg.plaync.com/a?charKey=1"}
	if err != nil || got != want {
		t.Fatalf("Profile = %+v, %v", got, err)
	}
	if f.got.URL.Query().Get("characterId") != "AbC=" {
		t.Errorf("characterId was mangled: %s", f.got.URL.RawQuery)
	}
}

func TestErrorsNeverNameTheCharacter(t *testing.T) {
	for name, f := range map[string]*fakeDoer{
		"network": {err: errors.New("no route")},
		"status":  {status: 500},
		"garbage": {status: 200, body: "<html>"},
	} {
		_, err := New(f).Search(context.Background(), "eu", "Secretname")
		if err == nil || strings.Contains(err.Error(), "Secretname") {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	if _, err := New(&fakeDoer{status: 404}).Profile(context.Background(), "eu", 1, "x"); !errors.Is(err, ErrNotFound) {
		t.Errorf("404 = %v, want ErrNotFound", err)
	}
}

func TestPortraitOnlyFromTheSitesOwnHost(t *testing.T) {
	for _, bad := range []string{"", "//evil.example/a.png", "https://evil.example/a.png", "https://profileimg.plaync.com.evil.example/a"} {
		if got := absolutePortrait(bad); got != "" {
			t.Errorf("absolutePortrait(%q) = %q", bad, got)
		}
	}
}
