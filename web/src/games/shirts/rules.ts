import type { MessageKey } from "../../i18n";
import { decodeStartOptions } from "./messages";

/** The lobby's rules card. With one round there is no final to explain. */
export function shirtsRules(options: string): MessageKey[] {
  const oneRound = decodeStartOptions(options).rounds === 1;
  return [
    "ss.rule.make",
    "ss.rule.deal",
    "ss.rule.design",
    "ss.rule.battle",
    oneRound ? "ss.rule.oneRound" : "ss.rule.final",
    "ss.rule.screen",
  ];
}
