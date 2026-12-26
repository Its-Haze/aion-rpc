import type { Preview } from "../../bindings/github.com/its-haze/aion-rpc/internal/app/models";
import { DiscordPresenceCard } from "./DiscordPresenceCard";

// One rendered preview as Discord would show it, with any text problems.
export function PreviewCard({ preview, appName }: { preview: Preview | null; appName?: string }) {
  if (!preview?.presence) return <div className="bg-surface-raised h-22 rounded-md" aria-hidden />;
  if (preview.hidden) {
    return <p className="text-muted bg-surface-raised rounded-md p-3 text-sm">Nothing is shown here.</p>;
  }
  const p = preview.presence;
  const warnings = preview.warnings ?? [];
  return (
    <>
      <DiscordPresenceCard
        details={p.Details}
        state={p.State}
        largeImage={p.LargeImage}
        largeText={p.LargeText}
        smallImage={p.SmallImage}
        smallText={p.SmallText}
        appName={appName}
        startUnixSeconds={p.Start}
      />
      {warnings.length > 0 && (
        <ul className="text-danger text-xs">
          {warnings.map((w) => (
            <li key={w}>{w}</li>
          ))}
        </ul>
      )}
    </>
  );
}
