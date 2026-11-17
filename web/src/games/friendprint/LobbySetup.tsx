import { useT } from "../../i18n";
import { Segmented } from "../../screens/Segmented";
import type { LobbySetupProps } from "../registry";
import {
  PACES,
  ROUND_COUNTS,
  decodeStartOptions,
  encodeStartOptions,
  type MatchOptions,
  type Pace,
  type RoundCount,
} from "./messages";
import { matchingSeconds, minutesFor } from "./rules";

// Friendprint's match setup. The host gets the controls; everyone else a
// read-out of the host's picks.
export function FriendprintLobbySetup({ value, onChange, onlineCount }: LobbySetupProps) {
  const { t } = useT();
  const opts = decodeStartOptions(value);
  const pace = (p: Pace) => t(`fp.setup.pace.${p}`);

  if (!onChange) {
    const rows: [string, string][] = [
      [t("fp.setup.rounds"), String(opts.rounds)],
      [t("fp.setup.pace"), pace(opts.secondsPerRole)],
    ];
    return (
      <dl className="setup-readout">
        {rows.map(([k, v]) => (
          <div key={k}>
            <dt>{k}</dt>
            <dd>{v}</dd>
          </div>
        ))}
      </dl>
    );
  }

  const set = (patch: Partial<MatchOptions>) => onChange(encodeStartOptions({ ...opts, ...patch }));
  // The estimate is for the table as it stands, or the smallest one that can
  // play while people are still joining.
  const players = Math.min(Math.max(onlineCount, 3), 12);

  return (
    <div className="fp-setup">
      <Segmented<RoundCount>
        name="fp-rounds"
        legend={t("fp.setup.rounds")}
        value={opts.rounds}
        options={ROUND_COUNTS.map((n) => ({ value: n, label: String(n) }))}
        onChange={(rounds) => set({ rounds })}
      />
      <Segmented<Pace>
        name="fp-pace"
        legend={t("fp.setup.pace")}
        value={opts.secondsPerRole}
        options={PACES.map((p) => ({ value: p, label: pace(p) }))}
        onChange={(secondsPerRole) => set({ secondsPerRole })}
      />
      <p className="status local-help">
        {t("fp.setup.help", {
          min: minutesFor(opts, players),
          n: players,
          secs: matchingSeconds(opts, players),
        })}
      </p>
    </div>
  );
}
