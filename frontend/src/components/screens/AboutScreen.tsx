import { Gamepad2, Globe, Info, Lightbulb, ShieldCheck, UserRound } from "lucide-react";
import type { ReactNode } from "react";
import { useEffect, useState } from "react";
import { GetVersion } from "../../../bindings/github.com/its-haze/aion-rpc/cmd/aion-rpc-gui/guiservice";
import { useCheckForUpdates } from "../../hooks/useCheckForUpdates";
import {
  AUTHOR_WEBSITE_URL,
  DISCORD_COMMUNITY_URL,
  GITHUB_PROFILE_URL,
  openExternal,
} from "../../lib/links";
import { DiscordIcon, GitHubIcon } from "../icons";
import { Button, SettingsCard } from "../ui";
import UpdateBanner from "../UpdateBanner";

// The About section: what the app is, who wrote it, and the running version.
export function AboutScreen() {
  const [version, setVersion] = useState("");
  const { checking, result: checkResult, check: handleCheck } = useCheckForUpdates();

  useEffect(() => {
    GetVersion().then(setVersion).catch(() => {});
  }, []);

  return (
    <div className="flex flex-col gap-8">
      <h1 className="text-xl font-semibold">About</h1>

      <SettingsCard
        icon={Info}
        title="Aion RPC"
        description={version ? `You're running v${version}.` : "Loading version…"}
        action={
          <>
            {checkResult && <span className="text-muted text-sm">{checkResult}</span>}
            <Button variant="secondary" onClick={handleCheck} disabled={checking}>
              {checking ? "Checking…" : "Check for updates"}
            </Button>
          </>
        }
      />

      <UpdateBanner />

      <div className="grid gap-8 lg:grid-cols-2">
        <SettingsCard
          icon={Gamepad2}
          title="What it does"
        >
          <p className="pt-1 text-sm leading-relaxed">
            Your Discord status shows where you are, what you're doing and who you're playing. It follows
            along when you change zone or switch character.
          </p>
        </SettingsCard>

        <SettingsCard
          icon={Lightbulb}
          title="Why it exists"
        >
          <p className="pt-1 text-sm leading-relaxed">
            Discord's built-in detection gives you the game's name and little more: no zone, no
            character, no way to word it yourself. Aion RPC fills in the rest.
          </p>
        </SettingsCard>

        <SettingsCard
          icon={ShieldCheck}
          title="Hands off the game"
        >
          <p className="pt-1 text-sm leading-relaxed">
            Aion RPC reads the log file the game already writes, the names of the portraits it
            saves, when your character settings were last opened, and your public character page. It never opens the game process, reads its
            memory, injects anything or changes a file.
          </p>
        </SettingsCard>

        <SettingsCard
          icon={UserRound}
          title="Made by haze"
          description="Built and maintained in my spare time, with help from everyone who files issues."
        >
          <AboutLink href={AUTHOR_WEBSITE_URL} icon={<Globe className="size-4" />}>
            My personal website
          </AboutLink>
          <AboutLink href={GITHUB_PROFILE_URL} icon={<GitHubIcon className="size-4" />}>
            github.com/its-haze
          </AboutLink>
          <AboutLink href={DISCORD_COMMUNITY_URL} icon={<DiscordIcon className="size-4" />}>
            Join the Discord community
          </AboutLink>
        </SettingsCard>
      </div>
    </div>
  );
}

// Same icon + label row the Help section uses for its external links.
function AboutLink({ href, icon, children }: { href: string; icon: ReactNode; children: ReactNode }) {
  return (
    <a
      href={href}
      onClick={(e) => {
        e.preventDefault();
        openExternal(href);
      }}
      className="text-muted hover:bg-surface-raised hover:text-text -mx-3 flex items-center gap-2 rounded-sm px-3 py-2 text-sm font-medium transition-colors"
    >
      {icon}
      {children}
    </a>
  );
}
