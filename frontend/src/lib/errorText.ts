// Turns whatever a backend call threw into one plain sentence.
export function errorText(e: unknown): string {
  const text = (e instanceof Error ? e.message : String(e)).trim();
  if (text === "") return "Something went wrong.";
  const sentence = text[0].toUpperCase() + text.slice(1);
  return /[.!?]$/.test(sentence) ? sentence : sentence + ".";
}
