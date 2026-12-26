import { PRIVACY_LEVELS } from "../lib/displayOptions";

export interface PrivacyPickerProps {
  value: string;
  onChange: (value: string) => void;
}

// The three privacy levels, each saying exactly what it takes away.
export function PrivacyPicker({ value, onChange }: PrivacyPickerProps) {
  return (
    <div role="radiogroup" aria-label="Privacy" className="grid gap-3 pt-1 sm:grid-cols-3">
      {PRIVACY_LEVELS.map((level) => {
        const active = level.value === value;
        return (
          <button
            key={level.value}
            type="button"
            role="radio"
            aria-checked={active}
            onClick={() => onChange(level.value)}
            className={
              "press flex flex-col gap-1 rounded-md border p-3 text-left " +
              (active ? "border-accent bg-accent-bg" : "border-border hover:border-accent-border")
            }
          >
            <span className="text-sm font-semibold">{level.label}</span>
            <span className="text-muted text-xs leading-relaxed">{level.hint}</span>
          </button>
        );
      })}
    </div>
  );
}
