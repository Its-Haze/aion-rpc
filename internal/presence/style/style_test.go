package style

import (
	"testing"

	"github.com/its-haze/aion-rpc/internal/presence/template"
)

func TestDefaultUsesKnownChoices(t *testing.T) {
	p := Default()
	if !ValidLarge(p.LargeImage) || !ValidSmall(p.SmallImage) || !ValidTimer(p.Timer) {
		t.Errorf("unknown choice: %+v", p)
	}
	for _, line := range []string{p.Details, p.State} {
		if _, unknown := template.Render(line, nil); len(unknown) > 0 {
			t.Errorf("%q uses unknown tokens %v", line, unknown)
		}
	}
}
