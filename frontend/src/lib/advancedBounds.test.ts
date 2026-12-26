import { describe, expect, it } from "vitest";
import {
  CUSTOM_PRESET_VALUE,
  UPDATE_INTERVAL_BOUNDS,
  clampToBounds,
  formatIntervalSeconds,
  isCustomAppId,
  resolveSelectValue,
} from "./advancedBounds";

describe("clampToBounds", () => {
  it("passes values already in range through unchanged", () => {
    expect(clampToBounds(1500, UPDATE_INTERVAL_BOUNDS)).toBe(1500);
  });

  it("clamps below the minimum", () => {
    expect(clampToBounds(10, UPDATE_INTERVAL_BOUNDS)).toBe(500);
  });

  it("clamps above the maximum", () => {
    expect(clampToBounds(999999, UPDATE_INTERVAL_BOUNDS)).toBe(10000);
  });

  it("falls back to the minimum for NaN", () => {
    expect(clampToBounds(NaN, UPDATE_INTERVAL_BOUNDS)).toBe(500);
  });
});

describe("formatIntervalSeconds", () => {
  it("formats a whole-second value with no decimal", () => {
    expect(formatIntervalSeconds(10000)).toBe("10s");
  });

  it("formats a fractional value to one decimal place", () => {
    expect(formatIntervalSeconds(1500)).toBe("1.5s");
  });

  it("rounds to the nearest tenth of a second", () => {
    expect(formatIntervalSeconds(1540)).toBe("1.5s");
    expect(formatIntervalSeconds(1560)).toBe("1.6s");
  });
});

describe("picking a Discord application", () => {
  const presets = { "Aion 2": "111", "Nyerk 2": "222" };

  it("shows the preset the saved id belongs to", () => {
    expect(resolveSelectValue("222", presets, false)).toBe("Nyerk 2");
    expect(isCustomAppId("222", presets)).toBe(false);
  });

  it("shows the custom choice for any other id, and while one is being typed", () => {
    expect(resolveSelectValue("999", presets, false)).toBe(CUSTOM_PRESET_VALUE);
    expect(resolveSelectValue("111", presets, true)).toBe(CUSTOM_PRESET_VALUE);
  });
});
