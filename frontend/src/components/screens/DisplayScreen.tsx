import { ChevronDown, EyeOff, LayoutTemplate, MessageSquareText } from "lucide-react";
import { useState } from "react";
import type { Config } from "../../../bindings/github.com/its-haze/aion-rpc/internal/config/models";
import { useDefaultConfig } from "../../hooks/useDefaultConfig";
import { usePreview } from "../../hooks/usePreview";
import { useSettings } from "../../hooks/useSettings";
import { withPrivacy, withShowCharacterSelect, withTemplate } from "../../lib/displayPatch";
import { PRESENCE_CONTEXT_LABELS, PRESENCE_CONTEXTS, type PresenceContext } from "../../lib/presenceContexts";
import { PreviewCard } from "../PreviewCard";
import { PrivacyPicker } from "../PrivacyPicker";
import { StatusBuilder, TokenList } from "../StatusBuilder";
import { Button, DebouncedTextField, Field, SettingsCard, Tabs, Toggle } from "../ui";

const INPUT = "border-border bg-surface-raised text-text w-full rounded-sm border px-3 py-1.5 text-sm";

// The Display section: the user's own combination, how much of it to share,
// and, folded away, text for single situations.
export function DisplayScreen() {
  const { cfg, error, applyPatch } = useSettings();
  const defaults = useDefaultConfig();
  const [showTexts, setShowTexts] = useState(false);

  if (!cfg) {
    return <p className="text-muted text-sm">Loading settings…</p>;
  }

  const written = Object.values(cfg.presence.templates ?? {}).filter((t) => t && (t.details || t.state)).length;

  return (
    <div className="flex flex-col gap-6">
      <h1 className="text-xl font-semibold">Display</h1>
      {error && <p className="text-danger text-sm">{error}</p>}

      <SettingsCard icon={LayoutTemplate} title="Your status" description="Click a part to change it.">
        <StatusBuilder cfg={cfg} onChange={(patch) => void applyPatch(patch)} />
      </SettingsCard>

      <SettingsCard icon={EyeOff} title="Privacy" description="Hidden details are never sent to Discord.">
        <PrivacyPicker value={cfg.display.privacy} onChange={(v) => void applyPatch((c) => withPrivacy(c, v))} />
      </SettingsCard>

      <SettingsCard icon={MessageSquareText} title="Situations">
        <Field
          id="show-character-select"
          label="Show presence at character select"
          onReset={
            defaults
              ? () => void applyPatch((c) => withShowCharacterSelect(c, defaults.presence.show_character_select))
              : undefined
          }
          isDefault={!defaults || cfg.presence.show_character_select === defaults.presence.show_character_select}
        >
          <Toggle
            id="show-character-select"
            checked={cfg.presence.show_character_select}
            onCheckedChange={(v) => void applyPatch((c) => withShowCharacterSelect(c, v))}
            label="Show presence at character select"
          />
        </Field>
        <Field
          id="situation-texts"
          label="Different text per situation"
          hint={written > 0 ? `In use for ${written} of ${PRESENCE_CONTEXTS.length}` : undefined}
        >
          <Button id="situation-texts" aria-expanded={showTexts} onClick={() => setShowTexts(!showTexts)}>
            {showTexts ? "Close" : "Edit"}
            <ChevronDown className={"size-4 transition-transform " + (showTexts ? "rotate-180" : "")} />
          </Button>
        </Field>
        {showTexts && (
          <>
            <Tabs
              defaultValue="open-world"
              items={PRESENCE_CONTEXTS.map((ctx) => ({
                value: ctx,
                label: PRESENCE_CONTEXT_LABELS[ctx],
                content: <SituationText ctx={ctx} cfg={cfg} applyPatch={applyPatch} />,
              }))}
            />
            <TokenList />
          </>
        )}
      </SettingsCard>
    </div>
  );
}

interface SituationTextProps {
  ctx: PresenceContext;
  cfg: Config;
  applyPatch: ReturnType<typeof useSettings>["applyPatch"];
}

function SituationText({ ctx, cfg, applyPatch }: SituationTextProps) {
  const preview = usePreview(cfg, ctx);
  const pair = cfg.presence.templates?.[ctx] ?? { details: "", state: "" };
  return (
    <div className="flex flex-col gap-3">
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
        {(["details", "state"] as const).map((line) => (
          <Field
            key={line}
            id={`${ctx}-${line}`}
            label={line === "details" ? "First line" : "Second line"}
            stacked
            onReset={() => void applyPatch((c) => withTemplate(c, ctx, { [line]: "" }))}
            isDefault={pair[line] === ""}
          >
            <DebouncedTextField
              id={`${ctx}-${line}`}
              value={pair[line]}
              onCommit={(v) => void applyPatch((c) => withTemplate(c, ctx, { [line]: v }))}
              placeholder="Blank uses your line above"
              className={INPUT}
            />
          </Field>
        ))}
      </div>
      <PreviewCard preview={preview} appName="Aion 2" />
    </div>
  );
}
