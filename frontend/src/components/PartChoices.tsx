import { RotateCcw } from "lucide-react";
import { useRef, useState, type ReactNode } from "react";
import type { Config } from "../../bindings/github.com/its-haze/aion-rpc/internal/config/models";
import type { RPCData } from "../../bindings/github.com/its-haze/aion-rpc/internal/discord/models";
import type { Parts } from "../../bindings/github.com/its-haze/aion-rpc/internal/presence/style/models";
import { useElapsedTime } from "../hooks/useElapsedTime";
import { usePreview } from "../hooks/usePreview";
import { useTemplateTokens } from "../hooks/useTemplateTokens";
import { LARGE_IMAGES, LINES, SMALL_IMAGES, TIMERS } from "../lib/displayOptions";
import { withPart } from "../lib/displayPatch";
import { hideBroken, localArt } from "../lib/presenceArt";
import { PART_LABELS } from "./EditableCard";
import { DebouncedTextField } from "./ui";

const OPTIONS: Record<keyof Parts, { value: string; label: string }[]> = {
  large_image: LARGE_IMAGES,
  small_image: SMALL_IMAGES,
  details: LINES,
  state: LINES,
  timer: TIMERS,
};

const WIDTHS: Record<keyof Parts, string> = {
  large_image: "w-76",
  small_image: "w-50",
  details: "w-[34rem]",
  state: "w-[34rem]",
  timer: "w-64",
};

export interface PartOptionsProps {
  cfg: Config;
  ctx: string;
  part: keyof Parts;
  defaultValue?: string;
  onPick: (value: string) => void;
  /** Called once a choice is made. Typing your own text keeps it open. */
  onDone: () => void;
}

// The options that drop down from a part of the card, each with its name and what it
// becomes for the character being played.
export function PartOptions({ cfg, ctx, part, defaultValue, onPick, onDone }: PartOptionsProps) {
  const value = cfg.display.parts[part];
  const options = OPTIONS[part];
  const isLine = part === "details" || part === "state";
  const [writing, setWriting] = useState(false);
  const own = isLine && (writing || (value !== "" && !options.some((o) => o.value === value)));
  const label = PART_LABELS[part];

  // The text field saves unsaved typing as it closes, which would undo a pick.
  const picked = useRef(false);
  function pick(next: string) {
    picked.current = true;
    onPick(next);
    onDone();
  }

  return (
    <section aria-label={label} className={`flex max-w-full flex-col gap-2 ${WIDTHS[part]}`}>
      <div className="flex items-center gap-2">
        <h3 className="text-sm font-semibold">{label}</h3>
        <button
          type="button"
          title="Reset to default"
          aria-label={`Reset ${label.toLowerCase()} to default`}
          disabled={defaultValue === undefined || value === defaultValue}
          onClick={() => defaultValue !== undefined && pick(defaultValue)}
          className="text-muted hover:text-text rounded-sm p-0.5 disabled:pointer-events-none disabled:opacity-0"
        >
          <RotateCcw className="size-3.5" />
        </button>
      </div>
      <div
        role="radiogroup"
        aria-label={label}
        className={part.endsWith("image") ? "flex flex-wrap gap-2" : isLine ? "grid grid-cols-2 gap-2" : "grid gap-2"}
      >
        {options.map((o) => (
          <Choice
            key={o.value}
            cfg={cfg}
            ctx={ctx}
            part={part}
            option={o}
            active={!own && o.value === value}
            onPick={() => pick(o.value)}
          />
        ))}
        {isLine && (
          <>
            <TextOption name="Nothing" active={!own && value === ""} onPick={() => pick("")} />
            {/* The card right above already shows what your own text becomes. */}
            <TextOption name="Your own text" wide active={own} onPick={() => setWriting(true)} />
          </>
        )}
      </div>
      {own && (
        <OwnText id={part} value={value} autoFocus={writing} onCommit={(text) => picked.current || onPick(text)} />
      )}
    </section>
  );
}

interface ChoiceProps {
  cfg: Config;
  ctx: string;
  part: keyof Parts;
  option: { value: string; label: string };
  active: boolean;
  onPick: () => void;
}

// Asks the app itself what this choice would show, privacy level included.
// Text set for single situations is left out, or every line would look alike.
function Choice({ cfg, ctx, part, option, active, onPick }: ChoiceProps) {
  const isLine = part === "details" || part === "state";
  const picked = isLine ? withLineAlone(cfg, option.value) : withPart(cfg, part, option.value);
  const draft = {
    ...cfg,
    ...picked,
    presence: { ...cfg.presence, templates: {} },
  };
  const p = usePreview(draft, ctx)?.presence;

  if (part === "large_image" || part === "small_image") {
    const round = part === "small_image";
    const src = p && (round ? p.SmallImage : p.LargeImage);
    return (
      <button
        type="button"
        role="radio"
        aria-checked={active}
        title={option.label}
        onClick={onPick}
        className="press group flex w-24 flex-col items-center gap-1.5"
      >
        <span
          className={
            "grid size-20 place-items-center overflow-hidden ring-2 ring-offset-2 ring-offset-[var(--color-surface)] " +
            (round ? "rounded-full " : "rounded-md ") +
            (active ? "ring-accent" : "group-hover:ring-accent-border ring-transparent")
          }
        >
          {src ? (
            <img key={src} src={localArt(src)} onError={hideBroken} alt="" className="size-full object-cover" />
          ) : (
            <span className="border-border size-full rounded-[inherit] border border-dashed" />
          )}
        </span>
        <span className={"text-center text-xs leading-tight " + (active ? "text-accent font-medium" : "text-muted")}>
          {option.label}
        </span>
      </button>
    );
  }
  return <TextOption name={option.label} result={p && <Result part={part} p={p} />} active={active} onPick={onPick} />;
}

// Two equal lines become one, so a line is tried out under a fixed first one.
function withLineAlone(cfg: Config, line: string): Partial<Config> {
  return {
    display: {
      ...cfg.display,
      parts: { ...cfg.display.parts, details: "Aion 2", state: line },
    },
  };
}

function Result({ part, p }: { part: keyof Parts; p: RPCData }) {
  const elapsed = useElapsedTime(p.Start);
  if (part === "timer") return elapsed ? `${elapsed} elapsed` : null;
  return p.State || "Nothing to show yet";
}

interface TextOptionProps {
  name: string;
  result?: ReactNode;
  active: boolean;
  wide?: boolean;
  onPick: () => void;
}

function TextOption({ name, result, active, wide, onPick }: TextOptionProps) {
  return (
    <button
      type="button"
      role="radio"
      aria-checked={active}
      onClick={onPick}
      className={
        "press flex min-w-0 flex-col justify-center rounded-md border px-3 py-1.5 text-left " +
        (wide ? "col-span-2 " : "") +
        (active ? "border-accent bg-accent-bg" : "border-border hover:border-accent-border")
      }
    >
      <span className={"text-sm font-medium " + (active ? "text-accent" : "")}>{name}</span>
      {result && <span className="text-muted max-w-full truncate text-sm empty:hidden">{result}</span>}
    </button>
  );
}

interface OwnTextProps {
  id: string;
  value: string;
  autoFocus: boolean;
  onCommit: (value: string) => void;
}

function OwnText({ id, value, autoFocus, onCommit }: OwnTextProps) {
  const tokens = useTemplateTokens();
  return (
    <div className="flex flex-col gap-2">
      <DebouncedTextField
        id={`${id}-own`}
        aria-label="Your own text"
        autoFocus={autoFocus}
        value={value}
        onCommit={onCommit}
        insertable={tokens.map((t) => `{${t}}`)}
        placeholder="Type anything"
        className="border-border bg-surface-raised text-text w-full rounded-sm border px-3 py-1.5 text-sm"
      />
    </div>
  );
}
