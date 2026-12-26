// The repository's own presence art, bundled so the app can draw it offline
// and before a new file has reached GitHub.
const files = import.meta.glob<string>("../../../assets/*.{png,jpg}", {
  eager: true,
  query: "?url",
  import: "default",
});

const byName = new Map(Object.entries(files).map(([path, url]) => [fileName(path), url]));

// Swaps a hotlinked address from internal/discord/assets.go for the bundled
// copy. Anything else, such as a character's portrait, is left alone.
export function localArt(url: string | undefined): string | undefined {
  if (!url?.includes("/aion-rpc/blob/")) return url;
  return byName.get(fileName(url)) ?? url;
}

// Hides a picture that fails to load, so it leaves a gap and no broken icon.
export function hideBroken(e: { currentTarget: HTMLImageElement }): void {
  e.currentTarget.style.visibility = "hidden";
}

function fileName(address: string): string {
  return address.split("?")[0].split("/").pop() ?? "";
}
