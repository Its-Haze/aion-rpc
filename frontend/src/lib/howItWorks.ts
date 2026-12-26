// Copy for the onboarding "How this works" screen. Kept out of the component so
// all four toggle combinations stay readable and testable in one place.
export interface HowItWorksInputs {
  launchAtStartup: boolean;
  notifyUpdates: boolean;
}

export interface TimelineStep {
  title: string;
  body: string;
}

export interface HowItWorksCopy {
  steps: TimelineStep[];
  updates: string;
}

export function howItWorksCopy({ launchAtStartup, notifyUpdates }: HowItWorksInputs): HowItWorksCopy {
  return {
    steps: [
      {
        title: "It starts",
        body: launchAtStartup
          ? "Aion RPC starts with Windows, minimized to the tray. You don't have to do anything."
          : "You start Aion RPC yourself. Any time works: before Aion 2, after Aion 2, or mid-dungeon. It catches up either way.",
      },
      {
        title: "It waits",
        body: "Until Aion 2 is running, it sits idle in the tray. No Discord status, no connection, nothing.",
      },
      {
        title: "Aion 2 opens, it connects",
        body: "It follows the log the game writes on your own PC, works out which character you picked, connects to Discord, and your status goes live.",
      },
      {
        title: "Aion 2 closes, it sleeps",
        body: "Back to idle, waiting for the next time.",
      },
    ],
    updates: notifyUpdates
      ? "Update notifications are on. You'll get a toast when a new version is ready."
      : "Update notifications are off. Check the Discord server for new releases, or turn them back on under Behavior.",
  };
}
