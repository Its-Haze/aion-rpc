import type { Config } from "../../bindings/github.com/its-haze/aion-rpc/internal/config/models";
import { useDefaultConfig } from "../hooks/useDefaultConfig";
import { usePreview } from "../hooks/usePreview";
import { useTemplateTokens } from "../hooks/useTemplateTokens";
import { withPart } from "../lib/displayPatch";
import { EditableCard } from "./EditableCard";
import { PartOptions } from "./PartChoices";

// Out in the world is where people spend most of their time.
const SITUATION = "open-world";

export interface StatusBuilderProps {
  cfg: Config;
  onChange: (patch: (cfg: Config) => Partial<Config>) => void;
}

// The card is the menu: click a part of it and its options drop down from it.
export function StatusBuilder({ cfg, onChange }: StatusBuilderProps) {
  const preview = usePreview(cfg, SITUATION);
  const defaults = useDefaultConfig()?.display.parts;

  return (
    <div className="flex flex-col gap-4 pt-3">
      <EditableCard
        preview={preview}
        parts={cfg.display.parts}
        menu={(part, close) => (
          <PartOptions
            cfg={cfg}
            ctx={SITUATION}
            part={part}
            defaultValue={defaults?.[part]}
            onPick={(value) => onChange((c) => withPart(c, part, value))}
            onDone={close}
          />
        )}
      />
    </div>
  );
}

export function TokenList() {
  const tokens = useTemplateTokens();
  return (
    <p className="text-muted py-1 text-xs leading-relaxed">
      You can use {tokens.map((t) => `{${t}}`).join(" ")}. One with nothing to show is left out.
    </p>
  );
}
