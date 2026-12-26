import { useEffect, useState } from "react";
import { GetPreview } from "../../bindings/github.com/its-haze/aion-rpc/cmd/aion-rpc-gui/guiservice";
import type { Preview } from "../../bindings/github.com/its-haze/aion-rpc/internal/app/models";
import type { Config } from "../../bindings/github.com/its-haze/aion-rpc/internal/config/models";
import { useCharacters } from "./useCharacters";

// Renders draft settings for one situation through the code a real send uses,
// so no screen has to imitate it. Refreshes when the characters change too.
export function usePreview(draft: Config, context: string): Preview | null {
  const [preview, setPreview] = useState<Preview | null>(null);
  const characters = useCharacters();
  // The callers build a fresh draft each render; comparing its content keeps
  // the effect from running forever.
  const key = JSON.stringify(draft);

  useEffect(() => {
    let cancelled = false;
    GetPreview(JSON.parse(key) as Config, context)
      .then((p) => {
        if (!cancelled) setPreview(p);
      })
      .catch(() => {});
    return () => {
      cancelled = true;
    };
  }, [key, context, characters]);

  return preview;
}
