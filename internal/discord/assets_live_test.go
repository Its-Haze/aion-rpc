package discord

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// This test hits the live network. It exists because a picture that stops
// resolving fails silently: Discord just shows nothing.
func TestLive_EveryAssetResolves(t *testing.T) {
	if testing.Short() {
		t.Skip("probes the network")
	}
	client := &http.Client{Timeout: 30 * time.Second}
	for _, url := range everyAssetURL() {
		resp, err := client.Get(url)
		if err != nil {
			t.Errorf("%s: %v", url, err)
			continue
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "image/") {
			t.Errorf("%s: status %d, type %q", url, resp.StatusCode, resp.Header.Get("Content-Type"))
		}
	}
}
