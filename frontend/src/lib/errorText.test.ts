import { describe, expect, it } from "vitest";
import { errorText } from "./errorText";

describe("errorText", () => {
  it("makes a sentence of a backend error", () => {
    expect(errorText(new Error("character lookup is turned off"))).toBe("Character lookup is turned off.");
    expect(errorText("Done.")).toBe("Done.");
    expect(errorText("")).toBe("Something went wrong.");
  });
});
