import type { Config } from "../../../bindings/github.com/its-haze/aion-rpc/internal/config/models";
import { withPrivacy } from "../../lib/displayPatch";
import { PrivacyPicker } from "../PrivacyPicker";
import { StatusBuilder } from "../StatusBuilder";

export interface SettingsStepProps {
  cfg: Config;
  applyPatch: (patch: Partial<Config>) => Promise<void>;
}

// Onboarding's settings screen: how much to share, then how it looks. Privacy
// comes first so the preview below already respects it.
export function SettingsStep({ cfg, applyPatch }: SettingsStepProps) {
  return (
    <div className="flex flex-col gap-4">
      <h1 className="text-2xl font-semibold">Pick what shows up</h1>
      <p className="text-muted text-base">You can change all of this later.</p>
      <PrivacyPicker value={cfg.display.privacy} onChange={(v) => void applyPatch(withPrivacy(cfg, v))} />
      <div className="border-border bg-surface rounded-lg border px-6 pb-6">
        <StatusBuilder cfg={cfg} onChange={(patch) => void applyPatch(patch(cfg))} />
      </div>
    </div>
  );
}
