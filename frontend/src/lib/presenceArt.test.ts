import { describe, expect, it } from "vitest";
import { localArt } from "./presenceArt";

const HOTLINK = "https://github.com/Its-Haze/aion-rpc/blob/main/assets/logo.png?raw=true";

describe("localArt", () => {
  it("uses the bundled copy of the app's own art", () => {
    expect(localArt(HOTLINK)).toContain("logo.png");
    expect(localArt(HOTLINK)).not.toContain("github.com");
  });

  it("leaves a portrait and a missing picture alone", () => {
    const portrait = "https://profileimg.plaync.com/x?charKey=1";
    expect(localArt(portrait)).toBe(portrait);
    expect(localArt(undefined)).toBeUndefined();
  });
});
