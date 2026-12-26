package template

import (
	"reflect"
	"testing"
)

func TestRender_Substitution(t *testing.T) {
	tests := []struct {
		name string
		tmpl string
		data map[string]string
		want string
	}{
		{
			name: "single token",
			tmpl: "{class}",
			data: map[string]string{"class": "Cleric"},
			want: "Cleric",
		},
		{
			name: "token among literal text",
			tmpl: "In a dungeon · {cp}",
			data: map[string]string{"cp": "2450"},
			want: "In a dungeon · 2450",
		},
		{
			name: "repeated token substituted every time",
			tmpl: "{zone} - playing {zone}",
			data: map[string]string{"zone": "Altgard"},
			want: "Altgard - playing Altgard",
		},
		{
			name: "literal two spaces between tokens are preserved",
			tmpl: "{title}  {class}",
			data: map[string]string{"title": "*", "class": "Cleric"},
			want: "*  Cleric",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, warnings := Render(tt.tmpl, tt.data)
			if got != tt.want {
				t.Errorf("Render() = %q, want %q", got, tt.want)
			}
			if len(warnings) != 0 {
				t.Errorf("warnings = %v, want none", warnings)
			}
		})
	}
}

func TestRender_UnknownTokenLeftLiteralAndReported(t *testing.T) {
	got, warnings := Render("hi {class} {foo} {bar} {foo}", map[string]string{
		"class": "Cleric",
	})
	if want := "hi Cleric {foo} {bar} {foo}"; got != want {
		t.Errorf("Render() = %q, want %q", got, want)
	}
	if want := []string{"foo", "bar"}; !reflect.DeepEqual(warnings, want) {
		t.Errorf("warnings = %v, want %v (first appearance, deduped)", warnings, want)
	}
}

func TestRender_EmptyTokenCollapse(t *testing.T) {
	tests := []struct {
		name string
		tmpl string
		data map[string]string
		want string
	}{
		{
			name: "leading empty token and its whitespace vanish",
			tmpl: "{title}  {class}",
			data: map[string]string{"class": "Cleric"},
			want: "Cleric",
		},
		{
			name: "trailing empty token leaves no space",
			tmpl: "In a dungeon {cp}",
			data: map[string]string{},
			want: "In a dungeon",
		},
		{
			name: "trailing empty token with dangling middot",
			tmpl: "In a dungeon · {cp}",
			data: map[string]string{},
			want: "In a dungeon",
		},
		{
			name: "middle empty token collapses to one space",
			tmpl: "{name} {cp} {zone}",
			data: map[string]string{"name": "Haze", "zone": "Altgard"},
			want: "Haze Altgard",
		},
		{
			name: "middle empty token between separators folds the run",
			tmpl: "{name} • {cp} • {zone}",
			data: map[string]string{"name": "Haze", "zone": "Altgard"},
			want: "Haze • Altgard",
		},
		{
			name: "everything empty renders empty",
			tmpl: "{zone}",
			data: map[string]string{},
			want: "",
		},
		{
			name: "non-empty middot separators inside a value are untouched",
			tmpl: "In a dungeon · {cp}",
			data: map[string]string{"cp": "2450 · Altgard · Cleric"},
			want: "In a dungeon · 2450 · Altgard · Cleric",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := Render(tt.tmpl, tt.data)
			if got != tt.want {
				t.Errorf("Render() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTokens_ReturnsACopy(t *testing.T) {
	Tokens()[0] = "clobbered"
	if Tokens()[0] != "zone" {
		t.Fatal("Tokens() handed out the backing slice")
	}
}
