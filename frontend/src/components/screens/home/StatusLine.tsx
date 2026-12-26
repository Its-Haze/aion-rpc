import type { StatusSnapshot } from "../../../../bindings/github.com/its-haze/aion-rpc/internal/app/models";
import { useCharacters } from "../../../hooks/useCharacters";
import { summarizeConnection, type ConnectionTone } from "../../../lib/connectionStatus";

const TONE_DOT: Record<ConnectionTone, string> = { ok: "bg-ok", warn: "bg-warn", idle: "bg-muted" };

// One sentence on what the app is doing right now, and as whom.
export function StatusLine({ status }: { status: StatusSnapshot | null }) {
  const { detail, tone } = summarizeConnection(status);
  const snapshot = useCharacters();
  const current = snapshot?.characters?.find((c) => c.key === snapshot.current);

  return (
    <p className="text-muted -mt-4 flex items-center gap-2 text-sm">
      <span className={`size-2 shrink-0 rounded-full ${TONE_DOT[tone]}`} />
      {detail}
      {current && status?.game_running && ` Playing as ${current.profile.name}.`}
    </p>
  );
}
