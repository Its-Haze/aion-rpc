import { Check, Plus, Search } from "lucide-react";
import { useState, type FormEvent } from "react";
import {
  AddCharacter,
  SearchCharacters,
} from "../../../bindings/github.com/its-haze/aion-rpc/cmd/aion-rpc-gui/guiservice";
import type { Match } from "../../../bindings/github.com/its-haze/aion-rpc/internal/aionapi/models";
import type { Config } from "../../../bindings/github.com/its-haze/aion-rpc/internal/config/models";
import { useCharacters } from "../../hooks/useCharacters";
import { REGIONS } from "../../lib/displayOptions";
import { withCharacters } from "../../lib/displayPatch";
import { errorText } from "../../lib/errorText";
import { hideBroken } from "../../lib/presenceArt";
import { Button, Select } from "../ui";

export interface CharacterSearchProps {
  cfg: Config;
  applyPatch: (patch: Partial<Config>) => Promise<void>;
}

// Finds a character by its exact name on the official site and adds it.
export function CharacterSearch({ cfg, applyPatch }: CharacterSearchProps) {
  const saved = new Set(useCharacters()?.characters?.map((c) => c.key));
  const [name, setName] = useState("");
  const [busy, setBusy] = useState(false);
  const [matches, setMatches] = useState<Match[] | null>(null);
  const [error, setError] = useState("");

  async function run(work: () => Promise<void>) {
    setBusy(true);
    setError("");
    try {
      await work();
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  function search(e: FormEvent) {
    e.preventDefault();
    if (busy || name.trim() === "") return;
    setMatches(null);
    void run(async () => setMatches((await SearchCharacters(name)) ?? []));
  }

  return (
    <div className="flex flex-col gap-3 pt-1">
      <form onSubmit={search} className="flex flex-wrap items-center gap-2">
        <Select
          aria-label="Region"
          disabled={busy}
          value={cfg.characters.region}
          onValueChange={(region) => {
            setMatches(null);
            void applyPatch(withCharacters(cfg, { region }));
          }}
          options={REGIONS}
        />
        <input
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder="Character name"
          aria-label="Character name"
          className="border-border bg-surface-raised text-text w-64 rounded-sm border px-3 py-1.5 text-sm"
        />
        <Button type="submit" variant="primary" disabled={busy || name.trim() === ""}>
          <Search className="size-4" />
          {busy ? "Working…" : "Find"}
        </Button>
      </form>

      {error && <p className="text-danger text-sm">{error}</p>}
      {matches?.length === 0 && (
        <p className="text-muted text-sm">
          No character with exactly that name. Check the spelling and the region. A new character can take a while to
          show up on the official site.
        </p>
      )}
      {matches?.map((m) => (
        <div key={m.character_id} className="bg-surface-raised flex items-center gap-3 rounded-md p-2">
          {m.portrait && <img src={m.portrait} onError={hideBroken} alt="" className="size-10 rounded-md object-cover" />}
          <div className="w-64 min-w-0">
            <div className="truncate text-sm font-medium">{m.name}</div>
            <div className="text-muted truncate text-xs">
              {[m.level > 0 && `Level ${m.level}`, m.faction, m.server].filter(Boolean).join(" · ")}
            </div>
          </div>
          {saved.has(m.key) ? (
            <span className="text-ok flex items-center gap-1 px-2 text-sm">
              <Check className="size-4" /> Added
            </span>
          ) : (
            <Button disabled={busy} onClick={() => void run(() => AddCharacter(m))}>
              <Plus className="size-4" /> Add
            </Button>
          )}
        </div>
      ))}
    </div>
  );
}
