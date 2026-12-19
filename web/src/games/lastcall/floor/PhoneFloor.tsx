import type { ComponentType, ReactNode } from "react";
import { useT, type MessageKey } from "../../../i18n";
import { Challenge, Step } from "../gen/lastcall_pb";
import { Waiting } from "../parts/small";
import { Vault } from "../parts/Vault";
import { challengeName } from "../rules";
import type { ActProps } from "./act";
import { Bet } from "./Bet";
import { Betray } from "./Betray";
import { Done } from "./Done";
import { Draw } from "./Draw";
import { Drinks } from "./Drinks";
import { Greed } from "./Greed";
import { Memory } from "./Memory";
import { Quip } from "./Quip";
import { Scramble } from "./Scramble";
import { Sums } from "./Sums";
import { Vote } from "./Vote";

/** What someone at risk does in each challenge. */
const PLAY: Record<number, ComponentType<ActProps>> = {
  [Challenge.POISON]: Drinks,
  [Challenge.MEMORY]: Memory,
  [Challenge.SCRAMBLE]: Scramble,
  [Challenge.SUMS]: Sums,
  [Challenge.SKETCH]: Draw,
  [Challenge.GREED]: Greed,
  [Challenge.BETRAY]: Betray,
  [Challenge.QUIP]: Quip,
};

/** What everyone else is told meanwhile. */
const WATCH: Record<number, MessageKey> = {
  [Challenge.POISON]: "lc.drink.watch",
  [Challenge.MEMORY]: "lc.memory.watchOthers",
  [Challenge.SCRAMBLE]: "lc.word.watch",
  [Challenge.SUMS]: "lc.sums.watch",
  [Challenge.SKETCH]: "lc.sketch.watch",
  [Challenge.GREED]: "lc.greed.watch",
  [Challenge.BETRAY]: "lc.betray.watch",
  [Challenge.QUIP]: "lc.quip.watch",
};

/** One step of a challenge on a phone: the thing to do, if it is this player's
 * turn to do it, and something to watch or bet on if it is not. */
export function PhoneFloor(props: ActProps) {
  const { step, view, people } = props;
  const { t } = useT();
  const atRisk = step.atRiskIds.includes(people.selfId);

  if (step.step === Step.WATCH) {
    return (
      <>
        <h1>{t("lc.memory.watch")}</h1>
        <Vault grid={step.grid} lit={step.lit} />
      </>
    );
  }
  if (step.step === Step.VOTE) return <Vote {...props} />;

  const myTurn = step.step === Step.POISON ? !atRisk : atRisk;
  if (myTurn) {
    if (view.myMove) return <Done {...props} />;
    if (step.step === Step.POISON) return <Drinks {...props} />;
    const Play = PLAY[step.challenge] ?? Drinks;
    return (
      <>
        {step.target > 0 && <p className="lc-target num">{t("lc.floor.target", { n: step.target })}</p>}
        <Play {...props} />
      </>
    );
  }

  let aside: ReactNode = null;
  if (step.letters.length > 0) {
    aside = (
      <div className="lc-letters">
        {step.letters.map((l, i) => (
          <span key={i} className="lc-letter">
            {l}
          </span>
        ))}
      </div>
    );
  } else if (step.prompt) aside = <p className="lc-slip">{step.prompt}</p>;
  return (
    <>
      <h1>{t(`lc.ch.${challengeName(step.challenge)}`)}</h1>
      <p className="lc-lead">{step.step === Step.POISON ? t("lc.poison.atRisk") : t(WATCH[step.challenge] ?? "lc.loading")}</p>
      {aside}
      {step.bets && <Bet {...props} />}
      <Waiting view={view} people={people} />
    </>
  );
}
