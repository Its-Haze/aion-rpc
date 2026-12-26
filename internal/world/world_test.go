package world

import (
	"encoding/json"
	"testing"

	"github.com/its-haze/aion-rpc/pkg/types"
)

func TestLookup(t *testing.T) {
	for id, want := range map[int]Place{
		1110:   {ID: 1110, Name: "Altgard", Kind: KindWorld},
		600123: {ID: 600123, Name: "Cradle of Nihility", Kind: KindDungeon, Art: "place-cradle-of-nihility.jpg"},
		20:     {ID: 20, Name: "Chaotic Lower Reshanta", Kind: KindAbyss},
		320005: {ID: 320005, Name: "Predator's Lair", Kind: KindSolo},
		600082: {ID: 600082, Name: "", Kind: KindRaid},
		699999: {ID: 699999, Name: "", Kind: KindDungeon},
		910034: {ID: 910034, Name: "", Kind: KindUnknown},
	} {
		if got := Lookup(id); got != want {
			t.Errorf("Lookup(%d) = %+v, want %+v", id, got, want)
		}
	}
}

func TestContextAndActivityCoverEveryKind(t *testing.T) {
	for _, kind := range []Kind{KindUnknown, KindWorld, KindSolo, KindDungeon, KindRaid, KindAbyss, KindArena, KindEvent} {
		p := Place{Kind: kind}
		if !types.IsContext(p.Context()) {
			t.Errorf("kind %q has no context", kind)
		}
		if p.Activity() == "" {
			t.Errorf("kind %q has no activity text", kind)
		}
	}
}

func TestSame(t *testing.T) {
	if !Same(600012, 600013) {
		t.Error("two difficulties of one dungeon should be the same place")
	}
	if Same(600082, 510030) || Same(910034, 900001) {
		t.Error("places without a name must not count as the same place")
	}
	if Same(1110, 600012) {
		t.Error("Altgard and a dungeon are different places")
	}
}

// A number listed twice would silently take whichever entry came last, and a
// misspelled kind would fall back to the open world.
func TestMapsFileIsConsistent(t *testing.T) {
	var entries []entry
	if err := json.Unmarshal(mapsJSON, &entries); err != nil {
		t.Fatal(err)
	}
	known := map[Kind]bool{KindWorld: true, KindSolo: true, KindDungeon: true, KindRaid: true, KindAbyss: true, KindArena: true, KindEvent: true}
	seen := map[int]string{}
	for _, e := range entries {
		if !known[e.Kind] {
			t.Errorf("%q has unknown kind %q", e.Name, e.Kind)
		}
		if len(e.IDs) == 0 {
			t.Errorf("%q lists no maps", e.Name)
		}
		for _, id := range e.IDs {
			if prev, dup := seen[id]; dup {
				t.Errorf("map %d is listed for both %q and %q", id, prev, e.Name)
			}
			seen[id] = e.Name
		}
	}
}
