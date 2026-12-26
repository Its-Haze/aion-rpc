import { Bell, Palette, Power } from "lucide-react";
import type { Config } from "../../../bindings/github.com/its-haze/aion-rpc/internal/config/models";
import { withLaunchAtStartup, withNotifyUpdates } from "../../lib/behaviorPatch";
import { SettingsCard, ThemePicker, Toggle } from "../ui";

export interface StartupStepProps {
  cfg: Config;
  applyPatch: (patch: Partial<Config>) => Promise<void>;
}

// Onboarding's app screen: settings about the app itself, not the presence it sends.
export function StartupStep({ cfg, applyPatch }: StartupStepProps) {
  return (
    <div className="flex flex-col gap-5">
      <h1 className="text-center text-3xl font-semibold">Make it yours</h1>
      <SettingsCard
        icon={Palette}
        title="Appearance"
        action={<ThemePicker value={cfg.theme} onChange={(t) => void applyPatch({ theme: t })} />}
      />
      <SettingsCard
        icon={Power}
        title="Start with Windows"
        description="Starts hidden in the tray."
        badge="Recommended"
        highlighted
        action={
          <Toggle
            id="onboarding-launch-at-startup"
            checked={cfg.behavior.launch_at_startup}
            onCheckedChange={(v) => void applyPatch(withLaunchAtStartup(cfg, v))}
            label="Start with Windows"
          />
        }
      />
      <SettingsCard
        icon={Bell}
        title="Update notifications"
        description="A game patch can need a new version of Aion RPC."
        badge="Recommended"
        highlighted
        action={
          <Toggle
            id="onboarding-notify-updates"
            checked={cfg.behavior.notify_updates}
            onCheckedChange={(v) => void applyPatch(withNotifyUpdates(cfg, v))}
            label="Update notifications"
          />
        }
      />
    </div>
  );
}
