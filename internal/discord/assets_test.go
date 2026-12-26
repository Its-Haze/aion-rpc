package discord

import (
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/its-haze/aion-rpc/internal/world"
)

// everyAssetURL lists each picture the presence builder can point Discord at.
func everyAssetURL() []string {
	urls := []string{LogoURL(), KeyArtURL(), SamplePortraitURL()}
	for class := range classFiles {
		urls = append(urls, classURL(class))
	}
	for _, kind := range []world.Kind{
		world.KindUnknown, world.KindWorld, world.KindSolo, world.KindDungeon,
		world.KindRaid, world.KindAbyss, world.KindArena, world.KindEvent,
	} {
		urls = append(urls, placeURL(world.Place{Kind: kind}))
	}
	for _, p := range world.All() {
		urls = append(urls, placeURL(p))
	}
	return urls
}

// Presence art is hotlinked out of this repository's assets/ folder, so
// deleting or renaming a file silently breaks every user's presence.
func TestAssetURLsPointAtFilesInTheRepository(t *testing.T) {
	for _, url := range everyAssetURL() {
		file, ok := strings.CutPrefix(url, assetBase)
		if !ok {
			t.Errorf("%q does not start with %q", url, assetBase)
			continue
		}
		file = strings.TrimSuffix(file, "?raw=true")
		if _, err := os.Stat(filepath.Join("..", "..", "assets", file)); err != nil {
			t.Errorf("%s is hotlinked but missing: %v", file, err)
		}
	}
}

// Discord draws presence art on whatever background the viewer's theme gives
// it, so a transparent edge reads as a notch cut out of the icon.
func TestAssetsAreFullyOpaque(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("..", "..", "assets", "*.*"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no assets found: %v", err)
	}
	for _, path := range paths {
		if x, y, bad := firstTransparent(t, path); bad {
			t.Errorf("%s is transparent at (%d,%d); the art has to fill the whole canvas", filepath.Base(path), x, y)
		}
	}
}

func firstTransparent(t *testing.T, path string) (int, int, bool) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		t.Fatalf("decoding %s: %v", path, err)
	}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a != 0xffff {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}
