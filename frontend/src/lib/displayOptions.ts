// The choices for each part of the presence. The values are the constants in
// internal/presence/style and internal/config; goParity.test.ts reads both.
export const LARGE_IMAGES = [
  { value: "portrait", label: "Character portrait" },
  { value: "class", label: "Class" },
  { value: "zone", label: "Where you are" },
  { value: "key-art", label: "Aion art" },
  { value: "logo", label: "App logo" },
];

export const SMALL_IMAGES = [
  { value: "class", label: "Class" },
  { value: "place", label: "Where you are" },
  { value: "logo", label: "App logo" },
  { value: "none", label: "Nothing" },
];

// The ready-made text lines. The value is the template itself, so a line
// typed by hand that matches one is shown as that choice.
export const LINES = [
  { value: "{name} · Lv {level} {class}", label: "Name, level and class" },
  { value: "Lv {level} {class}", label: "Level and class" },
  { value: "{class} · {cp} CP", label: "Class and combat power" },
  { value: "{legion} · {server}", label: "Legion and server" },
  { value: "{zone}", label: "Where you are" },
  { value: "{activity}", label: "What you're doing" },
  { value: "{activity} · {zone}", label: "What you're doing and where" },
];

export const TIMERS = [
  { value: "place", label: "Time in this place" },
  { value: "session", label: "Time since the game started" },
  { value: "none", label: "No timer" },
];

export const PRIVACY_LEVELS = [
  { value: "open", label: "Open", hint: "Shows everything you pick." },
  {
    value: "discreet",
    label: "Discreet",
    hint: "Hides your name, portrait, server, legion, title and power. Class, level and zone stay.",
  },
  {
    value: "private",
    label: "Private",
    hint: "Also hides class, level, faction and the exact zone. Only what you're doing is left.",
  },
];

export const REGIONS = [
  { value: "eu", label: "Europe" },
  { value: "nae", label: "North America East" },
  { value: "naw", label: "North America West" },
  { value: "as", label: "Asia" },
];
