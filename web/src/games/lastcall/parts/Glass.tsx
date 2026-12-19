/** A glass of something. Poisoned ones only ever look it in the reveal. */
export function Glass({ poisoned = false }: { poisoned?: boolean }) {
  return (
    <svg className="lc-glass-art" data-poisoned={poisoned} viewBox="0 0 48 60" aria-hidden="true">
      <path className="lc-glass-drink" d="M9 22h30l-3.6 30a4 4 0 0 1-4 3.5H16.6a4 4 0 0 1-4-3.5z" />
      <path className="lc-glass-rim" d="M5.5 4h37l-5.5 48a5 5 0 0 1-5 4.5H16a5 5 0 0 1-5-4.5z" />
    </svg>
  );
}
