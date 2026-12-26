// The situations in pkg/types/session.go, in display order. A test reads that
// file, so the two lists cannot drift apart.
export const PRESENCE_CONTEXTS = [
  "character-select",
  "open-world",
  "dungeon",
  "raid",
  "abyss",
  "arena",
] as const;

export type PresenceContext = (typeof PRESENCE_CONTEXTS)[number];

export const PRESENCE_CONTEXT_LABELS: Record<PresenceContext, string> = {
  "character-select": "Character select",
  "open-world": "Open world",
  dungeon: "Dungeon",
  raid: "Raid",
  abyss: "Abyss",
  arena: "Arena",
};

export function isPresenceContext(value: string): value is PresenceContext {
  return (PRESENCE_CONTEXTS as readonly string[]).includes(value);
}
