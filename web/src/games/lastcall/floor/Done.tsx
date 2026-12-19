import type { ReactNode } from "react";
import { useT } from "../../../i18n";
import { Waiting } from "../parts/small";
import type { ActProps } from "./act";

/** What this phone did in the step, as the server took it, while it waits for
 * the rest. */
export function Done({ step, view, people }: ActProps) {
  const { t } = useT();
  const move = view.myMove?.move;
  let title: string;
  let detail: ReactNode = null;
  switch (move?.case) {
    case "poison":
      title = t("lc.poison.done", { n: move.value + 1 });
      break;
    case "drink":
      title = t("lc.drink.done", { n: move.value + 1 });
      break;
    case "word":
      title = t("lc.word.done");
      detail = <p className="lc-word">{move.value}</p>;
      break;
    case "drawing":
      title = t("lc.sketch.done");
      break;
    case "text":
      title = t("lc.quip.done");
      detail = (
        <>
          <p className="lc-small-head">{step.prompt}</p>
          <p className="lc-mine">{move.value}</p>
        </>
      );
      break;
    case "take":
      title = t("lc.greed.done", { money: people.money(move.value) });
      break;
    case "betray":
      title = move.value ? t("lc.betray.tookIt") : t("lc.betray.refusedIt");
      break;
    default:
      title = t("lc.seat.done");
  }
  return (
    <>
      <h1>{title}</h1>
      {detail}
      <Waiting view={view} people={people} />
    </>
  );
}
