import { AppWindow, EyeOff, ShieldCheck, Users, type LucideIcon } from "lucide-react";
import { DISCORD_COMMUNITY_URL, DISCORD_DEVELOPER_PORTAL_URL, GITHUB_REPO_URL } from "./links";

export interface FaqLink {
  label: string;
  href: string;
}

export interface FaqEntry {
  question: string;
  answer: string;
  links?: FaqLink[];
}

export interface FaqGroup {
  id: string;
  title: string;
  icon: LucideIcon;
  entries: FaqEntry[];
}

// Plain data, no JSX: the screen owns rendering, including routing links
// through openExternal so the webview doesn't navigate itself.
export const FAQ_GROUPS: FaqGroup[] = [
  {
    id: "safety",
    title: "Is this safe?",
    icon: ShieldCheck,
    entries: [
      {
        question: "Does it touch the game?",
        answer:
          "No. It reads the log file Aion 2 already writes and checks whether the game is in the list of running programs. It never opens the game process, reads its memory, injects anything or changes a file. I can't speak for NCSOFT's rules, so read those if you want to be certain.",
        links: [{ label: "Read the source", href: GITHUB_REPO_URL }],
      },
      {
        question: "What leaves my PC?",
        answer:
          "Your status goes to Discord, with only what your privacy level allows. If character lookup is on, the names you search and the characters you play are requested from the official Aion 2 site. The app also asks GitHub for updates. There are no accounts and no tracking.",
      },
      {
        question: "Can I hide my name?",
        answer:
          "Yes. Under Display, Discreet hides everything that points to you, and Private leaves only what you're doing. Hidden details are removed before your status is built, so a {name} in your own text stays empty too.",
      },
      {
        question: "Why does Windows say it's dangerous?",
        answer:
          "It isn't code-signed, so SmartScreen gets twitchy about an .exe it hasn't seen before. That's the whole reason.",
      },
      {
        question: "Is this made by NCSOFT?",
        answer: "No. Independent open-source project, nothing to do with NCSOFT.",
      },
    ],
  },
  {
    id: "characters",
    title: "Characters",
    icon: Users,
    entries: [
      {
        question: "How does it know who I'm playing?",
        answer:
          "The log says that a character was picked but not which one. The game reads that character's settings file at the same moment, and the app goes by which file that was. It never looks inside. If that says nothing, it goes by the portrait the game saves. If that is missing too, it shows the one you played last after a login, and asks after a switch. You can always pick the right one in the window or from the tray icon. A new character is added the first time you play it. Remove one and it stays gone until you add it yourself.",
      },
      {
        question: "Why does it ask who I'm playing?",
        answer:
          "It couldn't tell, and it won't guess. Pick the character in the app or under Playing as in the tray menu. Your status shows where you are in the meantime.",
      },
      {
        question: "Why is my level or combat power old?",
        answer:
          "Those come from the official site, which updates on its own schedule. The app checks at most every 30 minutes while you play.",
      },
      {
        question: "My character can't be found",
        answer:
          "Type the full name and check the region. Characters made recently can take a while to appear on the official site.",
      },
    ],
  },
  {
    id: "not-showing",
    title: "Presence isn't showing",
    icon: EyeOff,
    entries: [
      {
        question: "Discord shows nothing at all",
        answer:
          "It only talks to Discord while Aion 2 is running, so your status clears on purpose when you close the game. Check you're on the Discord desktop app too, the browser has no Rich Presence.",
        links: [{ label: "Ask on Discord", href: DISCORD_COMMUNITY_URL }],
      },
      {
        question: "It says there's no game log",
        answer:
          "The game is running but its log isn't where it should be, so your status only says you're in Aion 2. Restart the game once. If it keeps happening, that's a bug worth reporting.",
      },
      {
        question: "It shows an activity but no zone name",
        answer:
          "The app doesn't know that map yet, which happens after a game patch. It shows what you're doing instead. Names are added in updates.",
      },
      {
        question: "Did I leave it paused?",
        answer:
          "Pause is on the Behavior page and it clears your status until you switch it back off. Worth a glance before assuming something's broken.",
      },
    ],
  },
  {
    id: "app",
    title: "Using the app",
    icon: AppWindow,
    entries: [
      {
        question: "I opened Aion RPC but Aion 2 didn't start",
        answer:
          "It doesn't launch the game, and that's deliberate: it's built to start with Windows, and nobody wants Aion 2 opening the moment they boot. Start it however you normally do and Aion RPC picks it up, even mid-dungeon.",
      },
      {
        question: "I closed the window and it's still running",
        answer:
          "On purpose. It hides to the tray so your presence keeps updating. Click the tray icon to bring the window back, right-click it for pause and quit, or make the X really mean quit under Behavior.",
      },
      {
        question: "Where are the logs?",
        answer:
          "Help page, Open logs folder. Copy diagnostics is faster and grabs everything I'd ask you for anyway. Neither contains your character names.",
      },
      {
        question: "Can I change the app name Discord shows?",
        answer:
          "Advanced page, Appears as. Pick Nyerk 2 if you miss the shugos, or point it at your own Discord application. The bold name and icon come from whichever you pick. The lines under it still come from Display.",
        links: [{ label: "Discord developer portal", href: DISCORD_DEVELOPER_PORTAL_URL }],
      },
    ],
  },
];
