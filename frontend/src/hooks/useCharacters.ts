import { Events } from "@wailsio/runtime";
import { GetCharacters } from "../../bindings/github.com/its-haze/aion-rpc/cmd/aion-rpc-gui/guiservice";
import type { Snapshot } from "../../bindings/github.com/its-haze/aion-rpc/internal/characters/models";
import { createExternalStore } from "./createExternalStore";

const CHARACTERS_CHANGED_EVENT = "characters:changed";

const store = createExternalStore<Snapshot | null>(null, () => {
  GetCharacters()
    .then((s) => store.setInitial(s))
    .catch(() => {});

  Events.On(CHARACTERS_CHANGED_EVENT, (ev: { data: Snapshot }) => store.set(ev.data));
});

// The saved characters and who is being played, kept in sync with the daemon.
export function useCharacters(): Snapshot | null {
  return store.useValue();
}
