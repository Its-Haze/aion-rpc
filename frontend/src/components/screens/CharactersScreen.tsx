import { Globe, Trash2, UserPlus, Users } from "lucide-react";
import { useState } from "react";
import {
  ChooseCharacter,
  RemoveCharacter,
} from "../../../bindings/github.com/its-haze/aion-rpc/cmd/aion-rpc-gui/guiservice";
import type { Character } from "../../../bindings/github.com/its-haze/aion-rpc/internal/characters/models";
import type { CharactersConfig } from "../../../bindings/github.com/its-haze/aion-rpc/internal/config/models";
import { useCharacters } from "../../hooks/useCharacters";
import { useDefaultConfig } from "../../hooks/useDefaultConfig";
import { useSettings } from "../../hooks/useSettings";
import { withCharacters } from "../../lib/displayPatch";
import { errorText } from "../../lib/errorText";
import { hideBroken } from "../../lib/presenceArt";
import { CharacterSearch } from "../characters/CharacterSearch";
import { Button, Dialog, Field, SettingsCard, Toggle } from "../ui";

const SOURCES: { key: "lookup"; label: string; hint: string }[] = [
  {
    key: "lookup",
    label: "Character lookup",
    hint: "Reads your public profile from the official site and adds a new character when you switch to it. Off keeps what was last saved.",
  },
];

// The Characters section: who the app knows, who is being played, and where
// it may look for that.
export function CharactersScreen() {
  const { cfg, error, applyPatch } = useSettings();
  const defaults = useDefaultConfig();
  const snapshot = useCharacters();
  const [removing, setRemoving] = useState<Character | null>(null);
  const [problem, setProblem] = useState("");

  if (!cfg) {
    return <p className="text-muted text-sm">Loading settings…</p>;
  }

  const list = snapshot?.characters ?? [];
  const playing = snapshot?.playing ?? false;

  function attempt(work: Promise<void>) {
    setProblem("");
    work.catch((e: unknown) => setProblem(errorText(e)));
  }

  function setSource(change: Partial<CharactersConfig>) {
    void applyPatch((c) => withCharacters(c, change));
  }

  return (
    <div className="flex flex-col gap-6">
      <h1 className="text-xl font-semibold">Characters</h1>
      {(error || problem) && <p className="text-danger text-sm">{error || problem}</p>}

      <SettingsCard
        icon={Users}
        title="Your characters"
      >
        {list.length === 0 && (
          <p className="text-muted py-2 text-sm">
            None yet. Until you add one, your status shows where you are but not who you are.
          </p>
        )}
        {list.map((c) => {
          const current = c.key === snapshot?.current;
          const facts = [
            `Level ${c.profile.level} ${c.profile.class}`,
            c.profile.combat_power > 0 && `${c.profile.combat_power.toLocaleString("en-US")} CP`,
            c.profile.server,
          ];
          return (
            <div key={c.key} className="flex items-center gap-3 py-2">
              {c.profile.portrait && (
                <img
                  key={c.profile.portrait}
                  src={c.profile.portrait}
                  onError={hideBroken}
                  alt="" className="size-12 rounded-md object-cover" />
              )}
              <div className="w-64 min-w-0">
                <div className="flex items-center gap-2">
                  <span className="truncate text-sm font-semibold">{c.profile.name}</span>
                  {current && (
                    <span className="border-accent-border text-accent rounded-full border px-2 text-xs font-medium">
                      Playing
                    </span>
                  )}
                </div>
                <div className="text-muted truncate text-xs">{facts.filter(Boolean).join(" · ")}</div>
              </div>
              {playing && !current && (
                <Button onClick={() => attempt(ChooseCharacter(c.key))}>I'm playing this one</Button>
              )}
              <Button
                variant="ghost"
                aria-label={`Remove ${c.profile.name}`}
                title="Remove"
                onClick={() => setRemoving(c)}
              >
                <Trash2 className="size-4" />
              </Button>
            </div>
          );
        })}
      </SettingsCard>

      <SettingsCard
        icon={UserPlus}
        title="Add a character"
        description="Use the exact name."
      >
        {cfg.characters.lookup ? (
          <CharacterSearch cfg={cfg} applyPatch={applyPatch} />
        ) : (
          <p className="text-muted py-2 text-sm">Turn the character lookup on below to search.</p>
        )}
      </SettingsCard>

      <SettingsCard
        icon={Globe}
        title="Where details come from"
      >
        {SOURCES.map(({ key, label, hint }) => (
          <Field
            key={key}
            id={key}
            label={label}
            hint={hint}
            onReset={defaults ? () => setSource({ [key]: defaults.characters[key] }) : undefined}
            isDefault={!defaults || cfg.characters[key] === defaults.characters[key]}
          >
            <Toggle
              id={key}
              checked={cfg.characters[key]}
              onCheckedChange={(v) => setSource({ [key]: v })}
              label={label}
            />
          </Field>
        ))}
      </SettingsCard>

      <Dialog
        open={removing !== null}
        onOpenChange={(open) => !open && setRemoving(null)}
        title={`Remove ${removing?.profile.name ?? ""}?`}
        description="Only from this app. You can add it again any time."
      >
        <div className="flex justify-end gap-2">
          <Button onClick={() => setRemoving(null)}>Keep it</Button>
          <Button
            variant="danger"
            onClick={() => {
              if (removing) attempt(RemoveCharacter(removing.key));
              setRemoving(null);
            }}
          >
            Remove
          </Button>
        </div>
      </Dialog>
    </div>
  );
}
