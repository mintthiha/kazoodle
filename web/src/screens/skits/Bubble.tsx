import type { Mark } from "./skits";

const INK = "#2a1f24";
const PAPER = "#fffaf0";

/** The pictures a speech bubble can hold, each drawn about (0, 0). */
const PICTURES: Record<Extract<Mark, string>, React.ReactNode> = {
  heart: (
    <path
      d="M0 15C-19 2 -17 -13 -8 -14C-3 -14 -1 -10 0 -7C2 -11 5 -14 10 -13C18 -10 17 4 0 15Z"
      fill="#e8433f"
      stroke={INK}
      strokeWidth={3.5}
      strokeLinejoin="round"
    />
  ),
  note: (
    <g fill={INK} stroke={INK} strokeWidth={4} strokeLinecap="round" strokeLinejoin="round">
      <path d="M-7 10V-12L11 -16V6" fill="none" />
      <ellipse cx={-11} cy={11} rx={4.5} ry={3.5} />
      <ellipse cx={7} cy={7} rx={4.5} ry={3.5} />
    </g>
  ),
  flake: (
    <path
      d="M0 -16V16M-14 -8L14 8M-14 8L14 -8M-5 -13L0 -8L5 -13M-5 13L0 8L5 13"
      fill="none"
      stroke="#2d6fd0"
      strokeWidth={3.5}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  ),
  cross: <path d="M-12 -12L12 11M12 -13L-11 12" stroke="#e8433f" strokeWidth={7.5} strokeLinecap="round" />,
};

/** A speech bubble, drawn to match the cast: paper inside, one heavy line.
 * It sits on the point it is placed at, its tail pointing down to it. */
export function Bubble({ mark }: { mark: Mark }) {
  return (
    <div className="sk-bubble">
      {typeof mark === "string" ? (
        <svg viewBox="-20 -20 40 40" width={40} height={40}>
          {PICTURES[mark]}
        </svg>
      ) : (
        <span>{mark.text}</span>
      )}
      <svg className="sk-tail" viewBox="0 0 30 20" width={30} height={20}>
        <path d="M5 0L14 16L24 0Z" fill={PAPER} />
        <path d="M5 1L14 16L24 1" fill="none" stroke={INK} strokeWidth={4} strokeLinejoin="round" />
      </svg>
    </div>
  );
}
