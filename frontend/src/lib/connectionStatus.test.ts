import { describe, expect, it } from "vitest";
import type { StatusSnapshot } from "../../bindings/github.com/its-haze/aion-rpc/internal/app/models";
import { summarizeConnection } from "./connectionStatus";

function snapshot(over: Partial<StatusSnapshot> = {}): StatusSnapshot {
  return {
    game_running: true,
    log_missing: false,
    discord_connected: true,
    paused: false,
    context: "open-world",
    presence: null,
    presence_cleared: false,
    ...over,
  };
}

describe("summarizeConnection", () => {
  it("reports connected when everything is up", () => {
    expect(summarizeConnection(snapshot())).toMatchObject({ label: "Connected", tone: "ok" });
  });

  it("shows a placeholder before the first snapshot lands", () => {
    expect(summarizeConnection(null).tone).toBe("idle");
  });

  it("puts pause ahead of every connection state", () => {
    const s = snapshot({ paused: true, game_running: false, discord_connected: false });
    expect(summarizeConnection(s).label).toBe("Paused");
  });

  it("treats a closed game as idle, not a fault", () => {
    const s = snapshot({ game_running: false, discord_connected: false });
    expect(summarizeConnection(s)).toMatchObject({ label: "Waiting for game", tone: "idle" });
  });

  it("says which half is missing", () => {
    expect(summarizeConnection(snapshot({ discord_connected: false })).label).toBe("No Discord");
    expect(summarizeConnection(snapshot({ log_missing: true })).label).toBe("No game log");
  });
});
