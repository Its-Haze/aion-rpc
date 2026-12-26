import type {
  CharactersConfig,
  Config,
  TemplatePair,
} from "../../bindings/github.com/its-haze/aion-rpc/internal/config/models";
import type { Parts } from "../../bindings/github.com/its-haze/aion-rpc/internal/presence/style/models";

// Pure patch builders for what the presence shows, shared by the Display and
// Characters screens and the onboarding walkthrough.

export function withPart<K extends keyof Parts>(cfg: Config, part: K, value: Parts[K]): Partial<Config> {
  return { display: { ...cfg.display, parts: { ...cfg.display.parts, [part]: value } } };
}

export function withPrivacy(cfg: Config, privacy: string): Partial<Config> {
  return { display: { ...cfg.display, privacy } };
}

export function withShowCharacterSelect(cfg: Config, enabled: boolean): Partial<Config> {
  return { presence: { ...cfg.presence, show_character_select: enabled } };
}

export function withTemplate(cfg: Config, context: string, change: Partial<TemplatePair>): Partial<Config> {
  const before = cfg.presence.templates?.[context] ?? { details: "", state: "" };
  return {
    presence: {
      ...cfg.presence,
      templates: { ...cfg.presence.templates, [context]: { ...before, ...change } },
    },
  };
}

export function withCharacters(cfg: Config, change: Partial<CharactersConfig>): Partial<Config> {
  return { characters: { ...cfg.characters, ...change } };
}
