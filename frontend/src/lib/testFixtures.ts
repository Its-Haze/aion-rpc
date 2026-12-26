import type { Config } from "../../bindings/github.com/its-haze/aion-rpc/internal/config/models";

// A representative Config tree for pure-logic tests; not the source of truth
// for defaults (internal/config.DefaultConfig() is), just a fixture shape.
export function DefaultConfig(): Config {
  return {
    schema_version: 1,
    discord_app_id: "1584228856884109437",
    theme: "system",
    onboarding_complete: false,
    display: {
      parts: { large_image: "portrait", small_image: "class", details: "{zone}", state: "{activity}", timer: "place" },
      privacy: "open",
    },
    presence: {
      show_character_select: true,
      templates: {
        "character-select": { details: "", state: "" },
        "open-world": { details: "", state: "" },
        dungeon: { details: "", state: "" },
        raid: { details: "", state: "" },
        abyss: { details: "", state: "" },
        arena: { details: "", state: "" },
      },
    },
    characters: { lookup: true, region: "eu" },
    behavior: {
      launch_at_startup: false,
      close_action: "ask",
      notify_updates: true,
    },
    advanced: {
      update_interval: 1500,
      debug_mode: false,
    },
  };
}
