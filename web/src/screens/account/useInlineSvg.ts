import { useEffect, useState } from "react";

/**
 * The text of the SVG at `url`, once it has loaded, or null until then and if it
 * cannot be had (offline, say). Inline, a picture's insides can be reached by the
 * page's CSS, which is how the login cast's eyes follow the mouse; as an <img>
 * they cannot. Only for our own bundled drawings: the text goes straight into the
 * page.
 */
export function useInlineSvg(url: string): string | null {
  const [text, setText] = useState<string | null>(null);
  useEffect(() => {
    // Set false on unmount, or on a new url, so a late answer is dropped.
    let live = true;
    fetch(url)
      .then((r) => (r.ok ? r.text() : null))
      .then((t) => {
        if (live && t?.trimStart().startsWith("<svg")) setText(t);
      })
      // Nothing to do: the caller keeps showing the plain picture.
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [url]);
  return text;
}
