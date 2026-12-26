package characters

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSettingsFiles_Identify(t *testing.T) {
	picked := time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC)
	// 2311<<48 plus a small number each, the way the game numbers characters.
	const ayla, bren, cleo = "650488671178326017", "650488671178326018", "650488671178326019"
	for name, tc := range map[string]struct {
		reads map[string]time.Duration
		want  string
	}{
		"the one read before the pick":   {map[string]time.Duration{ayla: -time.Hour, bren: -6 * time.Second}, "2311:" + bren},
		"the newer one after two picks":  {map[string]time.Duration{ayla: -15 * time.Second, bren: -4 * time.Second}, "2311:" + bren},
		"none read in time":              {map[string]time.Duration{ayla: -time.Minute, bren: time.Minute}, ""},
		"all read at once by a scan":     {map[string]time.Duration{ayla: -5100 * time.Millisecond, bren: -5 * time.Second, cleo: -4900 * time.Millisecond}, ""},
		"a number without a server part": {map[string]time.Duration{"12345": -5 * time.Second}, ""},
		"no files":                       {nil, ""},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			at := map[string]time.Time{}
			for id, d := range tc.reads {
				p := filepath.Join(dir, "CharacterDeviceSetting_"+id+".json")
				if err := os.WriteFile(p, nil, 0o644); err != nil {
					t.Fatal(err)
				}
				at[p] = picked.Add(d)
			}
			f := SettingsFiles{
				Pattern:  filepath.Join(dir, "*.json"),
				LastRead: func(p string) (time.Time, bool) { a, ok := at[p]; return a, ok },
			}
			if key, ok := f.Identify(picked); key != tc.want || ok != (tc.want != "") {
				t.Errorf("got %q, %v, want %q", key, ok, tc.want)
			}
		})
	}
}
