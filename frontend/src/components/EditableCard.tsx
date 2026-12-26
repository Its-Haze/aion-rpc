import { Plus } from "lucide-react";
import { useState, type ReactNode } from "react";
import type { Preview } from "../../bindings/github.com/its-haze/aion-rpc/internal/app/models";
import type { Parts } from "../../bindings/github.com/its-haze/aion-rpc/internal/presence/style/models";
import { useElapsedTime } from "../hooks/useElapsedTime";
import { hideBroken, localArt } from "../lib/presenceArt";
import { GameControllerIcon } from "./icons";
import { Popover } from "./ui";

// In the order the card reads, which is also the order of the choices.
export const PART_LABELS: Record<keyof Parts, string> = {
  large_image: "Large image",
  small_image: "Small image",
  details: "First line",
  state: "Second line",
  timer: "Timer",
};

export interface EditableCardProps {
  preview: Preview | null;
  parts: Parts;
  /** What drops down from a part when it is clicked. */
  menu: (part: keyof Parts, close: () => void) => ReactNode;
}

// The Discord card with each of its five parts clickable. A part that shows
// nothing keeps a dashed spot, so it can be brought back.
export function EditableCard({ preview, parts, menu }: EditableCardProps) {
  const [open, setOpen] = useState<keyof Parts | null>(null);
  const p = preview?.presence;
  const elapsed = useElapsedTime(p?.Start ?? 0);
  // With no first line the second one moves up. It is still the second one
  // to the user, so it stays in its own spot here.
  const movedUp = parts.details === "" && parts.state !== "" && !p?.State;
  const warnings = preview?.warnings ?? [];

  const spot = (part: keyof Parts, shape: string, children: ReactNode) => (
    <Popover
      open={open === part}
      onOpenChange={(next) => setOpen(next ? part : null)}
      label={PART_LABELS[part]}
      trigger={
        <button
          type="button"
          data-part={part}
          title={`Change the ${PART_LABELS[part].toLowerCase()}`}
          aria-label={`Change the ${PART_LABELS[part].toLowerCase()}`}
          className={
            `press text-left ${shape} ring-2 ` +
            (open === part ? "ring-accent" : "ring-border hover:ring-accent-border")
          }
        >
          {children}
        </button>
      }
    >
      {menu(part, () => setOpen(null))}
    </Popover>
  );
  const empty = (part: keyof Parts) => (
    <span className="text-muted border-border flex items-center gap-1 rounded-sm border border-dashed px-1.5 text-xs">
      <Plus className="size-3" />
      {PART_LABELS[part]}
    </span>
  );
  const line = (part: keyof Parts, text: string | undefined, className: string) =>
    spot(
      part,
      "block max-w-full rounded-sm px-1.5 py-0.5",
      text ? <span className={`line-clamp-2 block break-words ${className}`}>{text}</span> : empty(part),
    );

  if (!p) return <div className="bg-surface-raised h-28 rounded-md" aria-hidden />;
  return (
    <>
      <div className="bg-surface-raised flex items-center gap-5 rounded-md p-5">
        <div className="relative size-24 shrink-0">
          {spot(
            "large_image",
            "block size-24 overflow-hidden rounded-md",
            <img
              key={p.LargeImage}
              src={localArt(p.LargeImage)}
              onError={hideBroken}
              alt=""
              className="size-full object-cover"
            />,
          )}
          <span className="absolute -right-2.5 -bottom-2.5">
            {spot(
              "small_image",
              "bg-surface-raised grid size-10 place-items-center rounded-full p-0.5",
              p.SmallImage ? (
                <img
                  key={p.SmallImage}
                  src={localArt(p.SmallImage)}
                  onError={hideBroken}
                  alt=""
                  className="size-full rounded-full object-cover"
                />
              ) : (
                <span className="text-muted border-border grid size-full place-items-center rounded-full border border-dashed">
                  <Plus className="size-3" />
                </span>
              ),
            )}
          </span>
        </div>
        <div className="flex min-w-0 flex-col items-start gap-1.5">
          <div className="px-1.5 text-sm font-semibold">Aion 2</div>
          {line("details", movedUp ? "" : p.Details, "text-sm")}
          {line("state", movedUp ? p.Details : p.State, "text-muted text-sm")}
          {spot(
            "timer",
            "block rounded-sm px-1.5 py-0.5",
            elapsed ? (
              <span className="text-muted flex items-center gap-1 text-xs">
                <GameControllerIcon className="size-3" />
                {elapsed} elapsed
              </span>
            ) : (
              empty("timer")
            ),
          )}
        </div>
      </div>
      {warnings.length > 0 && (
        <ul className="text-danger pt-1 text-xs">
          {warnings.map((w) => (
            <li key={w}>{w}</li>
          ))}
        </ul>
      )}
    </>
  );
}
