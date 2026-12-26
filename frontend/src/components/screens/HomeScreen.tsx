import { useStatus } from "../../hooks/useStatus";
import { FeatureList } from "./home/FeatureList";
import { GithubCta } from "./home/GithubCta";
import { PresencePreview } from "./home/PresencePreview";
import { StatusLine } from "./home/StatusLine";
import { SupportCta } from "./home/SupportCta";

// The Home dashboard: one status line, the last-sent presence, what the app
// adds over Discord's own game detection, and the two closing asks.
export function HomeScreen() {
  const status = useStatus();

  return (
    <div className="flex flex-col gap-6">
      <h1 className="text-xl font-semibold">Home</h1>
      <StatusLine status={status} />
      <PresencePreview status={status} />
      <FeatureList />
      <GithubCta />
      <SupportCta />
    </div>
  );
}
