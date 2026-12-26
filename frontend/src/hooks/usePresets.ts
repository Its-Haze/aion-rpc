import { GetPresets } from "../../bindings/github.com/its-haze/aion-rpc/cmd/aion-rpc-gui/guiservice";
import type { AppPresets } from "../lib/advancedBounds";
import { createExternalStore } from "./createExternalStore";

// The list is fixed for the app's lifetime, so it is fetched once and shared.
const store = createExternalStore<AppPresets>({}, () => {
  GetPresets()
    .then((p) => store.set(p ?? {}))
    .catch(() => {});
});

export function usePresets(): AppPresets {
  return store.useValue();
}
