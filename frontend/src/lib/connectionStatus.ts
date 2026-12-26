import type { StatusSnapshot } from "../../bindings/github.com/its-haze/aion-rpc/internal/app/models";

export type ConnectionTone = "ok" | "warn" | "idle";

export interface ConnectionSummary {
  /** Short, for the sidebar. */
  label: string;
  /** One sentence, for Home. */
  detail: string;
  tone: ConnectionTone;
}

// Collapses the status snapshot into one line. Order is precedence: an
// explicit pause outranks everything, and a closed game means nothing else runs.
export function summarizeConnection(status: StatusSnapshot | null): ConnectionSummary {
  if (!status) return { label: "Starting up", detail: "Just a moment.", tone: "idle" };
  if (status.paused) {
    return { label: "Paused", detail: "Presence is paused. Turn it back on under Behavior.", tone: "warn" };
  }
  if (!status.game_running) {
    return { label: "Waiting for game", detail: "Idle until you start Aion 2.", tone: "idle" };
  }
  if (!status.discord_connected) {
    return { label: "No Discord", detail: "Aion 2 is running, but Discord isn't reachable yet.", tone: "warn" };
  }
  // Presence still goes out here, with only the game's name and a timer.
  if (status.log_missing) {
    return {
      label: "No game log",
      detail: "Connected, but the game's log can't be found, so your status only says you're in Aion 2.",
      tone: "warn",
    };
  }
  return { label: "Connected", detail: "Aion 2 is running and your status is live.", tone: "ok" };
}
