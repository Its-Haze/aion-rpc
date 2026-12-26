import type { Config } from "../../../bindings/github.com/its-haze/aion-rpc/internal/config/models";
import { useCharacters } from "../../hooks/useCharacters";
import { CharacterSearch } from "../characters/CharacterSearch";

export interface CharacterStepProps {
  cfg: Config;
  applyPatch: (patch: Partial<Config>) => Promise<void>;
}

// Onboarding's character screen. Skippable: presence works without one.
export function CharacterStep({ cfg, applyPatch }: CharacterStepProps) {
  const added = useCharacters()?.characters ?? [];
  return (
    <div className="flex flex-col gap-4">
      <h1 className="text-2xl font-semibold">Who do you play?</h1>
      <p className="text-muted text-base">
        Your status can show their portrait, class and level. You can also add
        them later.
      </p>
      <section className="border-border bg-surface rounded-lg border p-6">
        <CharacterSearch cfg={cfg} applyPatch={applyPatch} />
      </section>
      {added.length > 0 && (
        <p className="text-muted text-sm">
          Added so far: {added.map((c) => c.profile.name).join(", ")}
        </p>
      )}
    </div>
  );
}
