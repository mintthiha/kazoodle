import { useT } from "../../i18n";
import { Segmented } from "../../screens/Segmented";
import type { LobbySetupProps } from "../registry";
import { ROUND_COUNTS, decodeStartOptions, encodeStartOptions, type RoundCount } from "./messages";

/** Roughly how long a match takes, from the phase clocks: one creation round
 * is about 7 minutes, its showdown about half a minute per shirt. */
function minutesFor(rounds: number, players: number): number {
  const shirts = Math.max(players, 3);
  const round = 7 + (shirts * 0.5);
  return Math.round(rounds * round + (rounds > 1 ? 1 : 0));
}

// Shirt Showdown's match setup: one round or two plus a final. The host gets
// the control; everyone else a read-out of the host's pick.
export function ShirtsLobbySetup({ value, onChange, onlineCount }: LobbySetupProps) {
  const { t } = useT();
  const opts = decodeStartOptions(value);
  const label = (n: RoundCount) => (n === 1 ? t("ss.setup.short") : t("ss.setup.full"));

  if (!onChange) {
    return (
      <dl className="setup-readout">
        <div>
          <dt>{t("ss.setup.label")}</dt>
          <dd>{label(opts.rounds)}</dd>
        </div>
      </dl>
    );
  }

  return (
    <div>
      <Segmented<RoundCount>
        name="rounds"
        legend={t("ss.setup.label")}
        value={opts.rounds}
        options={ROUND_COUNTS.map((n) => ({ value: n, label: label(n) }))}
        onChange={(rounds) => onChange(encodeStartOptions({ rounds }))}
      />
      <p className="status local-help">{t("ss.setup.help", { min: minutesFor(opts.rounds, onlineCount) })}</p>
    </div>
  );
}
