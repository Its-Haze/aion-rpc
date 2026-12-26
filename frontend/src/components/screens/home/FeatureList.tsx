import { Check, Sparkles } from "lucide-react";
import { SettingsCard } from "../../ui";

interface Feature {
  title: string;
  detail: string;
}

// What this app puts on a profile that Discord's own game detection does not. Every
// line here is something the app actually does today.
const FEATURES: Feature[] = [
  {
    title: "The character you're playing",
    detail: "Their portrait, class and level, worked out again every time you switch.",
  },
  {
    title: "Where you are",
    detail: "The zone or dungeon by name, with a timer for how long you've been there.",
  },
  {
    title: "Your look",
    detail: "Click a part of your status and pick what it shows.",
  },
  {
    title: "Your own wording",
    detail: "Write your own text, and a different one for raids, the Abyss or the arena.",
  },
  {
    title: "Your privacy",
    detail: "Three levels, from showing everything to only that you're in a dungeon.",
  },
];

// The Home dashboard's pitch: what the app adds, for someone deciding whether
// to keep it running.
export function FeatureList() {
  return (
    <SettingsCard
      icon={Sparkles}
      title="What this adds"
    >
      <dl className="flex flex-col gap-3 pt-1">
        {FEATURES.map((feature) => (
          <div key={feature.title} className="flex items-start gap-3">
            <Check className="text-ok mt-0.5 size-4 shrink-0" aria-hidden />
            <div className="flex flex-col gap-0.5">
              <dt className="text-sm font-medium">{feature.title}</dt>
              <dd className="text-muted text-xs leading-relaxed">{feature.detail}</dd>
            </div>
          </div>
        ))}
      </dl>
    </SettingsCard>
  );
}
