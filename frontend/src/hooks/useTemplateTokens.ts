import { GetTemplateTokens } from "../../bindings/github.com/its-haze/aion-rpc/cmd/aion-rpc-gui/guiservice";
import { createExternalStore } from "./createExternalStore";

// The list is built into the binary, so one fetch is enough.
const tokens = createExternalStore<string[]>([], () => {
  GetTemplateTokens()
    .then((t) => tokens.set(t ?? []))
    .catch(() => {});
});

export function useTemplateTokens(): string[] {
  return tokens.useValue();
}
