import { describe, expect, it } from "vitest";
import configGo from "../../../internal/config/config.go?raw";
import styleGo from "../../../internal/presence/style/style.go?raw";
import sessionGo from "../../../pkg/types/session.go?raw";
import { LARGE_IMAGES, LINES, PRIVACY_LEVELS, REGIONS, SMALL_IMAGES, TIMERS } from "./displayOptions";
import { PRESENCE_CONTEXTS } from "./presenceContexts";

// Pulls the string constants whose names start with prefix out of Go source.
function goConstants(source: string, prefix: string): string[] {
  return [...source.matchAll(new RegExp(`^\\s+${prefix}\\w+\\s+(?:\\w+\\s+)?= "([^"]*)"`, "gm"))].map((m) => m[1]);
}

const values = (options: { value: string }[]) => options.map((o) => o.value).sort();

describe("the choices the screens offer", () => {
  it.each([
    ["Large", styleGo, LARGE_IMAGES],
    ["Small", styleGo, SMALL_IMAGES],
    ["Timer", styleGo, TIMERS],
    ["Privacy", configGo, PRIVACY_LEVELS],
    ["Region", configGo, REGIONS],
  ])("match the Go constants starting with %s", (prefix, source, options) => {
    expect(values(options)).toEqual(goConstants(source, prefix).sort());
  });

  it("include both default lines", () => {
    const lines = [...styleGo.matchAll(/(?:Details|State): +"([^"]*)"/g)].map((m) => m[1]);
    expect(lines).toHaveLength(2);
    const offered = LINES.map((l) => l.value);
    expect(lines.filter((l) => !offered.includes(l))).toEqual([]);
  });

  it("cover every situation the backend knows", () => {
    expect([...PRESENCE_CONTEXTS].sort()).toEqual(goConstants(sessionGo, "Context").sort());
  });
});
