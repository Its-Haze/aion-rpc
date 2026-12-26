import { UserRound } from "lucide-react";
import { ChooseCharacter } from "../../../bindings/github.com/its-haze/aion-rpc/cmd/aion-rpc-gui/guiservice";
import { useCharacters } from "../../hooks/useCharacters";
import { Button } from "../ui";

// Shown when the app can't tell which character is in the game. After a login
// it already shows the last played one, so one click settles it.
export function CharacterPrompt({ onAdd }: { onAdd: () => void }) {
  const snapshot = useCharacters();
  if (!snapshot?.asking && !snapshot?.assumed) return null;
  const list = snapshot.characters ?? [];
  const assumed = snapshot.assumed ? list.find((c) => c.key === snapshot.current) : undefined;

  function question() {
    if (assumed) return `Showing ${assumed.profile.name}, the character you played last. Is that right?`;
    if (snapshot?.stranger || list.length === 0) return "You're playing a character you haven't added yet.";
    return "Who are you playing?";
  }

  return (
    <div role="status" className="border-accent-border bg-accent-bg flex flex-wrap items-center gap-3 border-b px-6 py-3">
      <UserRound className="size-5 shrink-0" />
      <p className="text-sm font-medium">{question()}</p>
      <div className="flex flex-wrap gap-2">
        {assumed && (
          <Button variant="primary" onClick={() => void ChooseCharacter(assumed.key).catch(() => {})}>
            Yes
          </Button>
        )}
        {list
          .filter((c) => c !== assumed)
          .map((c) => (
            <Button key={c.key} onClick={() => void ChooseCharacter(c.key).catch(() => {})}>
              {c.profile.name}
            </Button>
          ))}
        <Button variant={assumed ? "secondary" : "primary"} onClick={onAdd}>
          Add a character
        </Button>
      </div>
    </div>
  );
}
