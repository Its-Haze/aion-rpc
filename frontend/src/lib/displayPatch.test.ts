import { describe, expect, it } from "vitest";
import { DefaultConfig } from "./testFixtures";
import {
  withPrivacy,
  withCharacters,
  withPart,
  withShowCharacterSelect,
  withTemplate,
} from "./displayPatch";

describe("withPart", () => {
  it("changes one part and keeps the rest", () => {
    const cfg = DefaultConfig();
    expect(withPart(cfg, "timer", "none").display).toEqual({
      ...cfg.display,
      parts: { ...cfg.display.parts, timer: "none" },
    });
  });
});

describe("withTemplate", () => {
  it("changes one line of one situation", () => {
    const cfg = { ...DefaultConfig(), ...withTemplate(DefaultConfig(), "raid", { details: "Raid night" }) };
    const next = withTemplate(cfg, "raid", { state: "{zone}" });
    expect(next.presence?.templates?.raid).toEqual({ details: "Raid night", state: "{zone}" });
    expect(next.presence?.templates?.dungeon).toEqual({ details: "", state: "" });
  });
});

describe("the other patches", () => {
  it("keep their sibling fields", () => {
    const cfg = DefaultConfig();
    expect(withPrivacy(cfg, "private").display).toEqual({ ...cfg.display, privacy: "private" });
    expect(withShowCharacterSelect(cfg, false).presence).toEqual({ ...cfg.presence, show_character_select: false });
    expect(withCharacters(cfg, { region: "as" }).characters).toEqual({ ...cfg.characters, region: "as" });
  });
});
