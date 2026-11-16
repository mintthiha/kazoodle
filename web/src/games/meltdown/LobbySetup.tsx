import { useT } from "../../i18n";
import { Segmented } from "../../screens/Segmented";
import type { LobbySetupProps } from "../registry";
import { minutesFor } from "./rules";
import {
  ANSWER_SECONDS,
  ROUND_COUNTS,
  TWIST_SECONDS,
  VOTE_SECONDS,
  decodeStartOptions,
  encodeStartOptions,
  type MatchOptions,
  type RoundCount,
} from "./messages";

// Internet Meltdown's match setup. The host gets the controls; everyone else a
// read-out of the host's picks.
export function MeltdownLobbySetup({ value, onChange, onlineCount }: LobbySetupProps) {
  const { t } = useT();
  const opts = decodeStartOptions(value);
  const secs = (n: number) => t("md.setup.seconds", { n });
  const onOff = (on: boolean) => (on ? t("md.setup.on") : t("md.setup.off"));
  const content = (family: boolean) => (family ? t("md.setup.family") : t("md.setup.unrestricted"));

  if (!onChange) {
    const rows: [string, string][] = [
      [t("md.setup.rounds"), String(opts.rounds)],
      [t("md.setup.picture"), onOff(opts.pictureRound)],
      [t("md.setup.content"), content(opts.family)],
      [t("md.setup.clocks"), `${secs(opts.answerSeconds)} · ${secs(opts.twistSeconds)} · ${secs(opts.voteSeconds)}`],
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

  return (
    <div className="md-setup">
      <Segmented<RoundCount>
        name="md-rounds"
        legend={t("md.setup.rounds")}
        value={opts.rounds}
        options={ROUND_COUNTS.map((n) => ({ value: n, label: String(n) }))}
        onChange={(rounds) => set({ rounds })}
      />
      <Segmented<"on" | "off">
        name="md-picture"
        legend={t("md.setup.picture")}
        value={opts.pictureRound ? "on" : "off"}
        options={[
          { value: "on", label: t("md.setup.on") },
          { value: "off", label: t("md.setup.off") },
        ]}
        onChange={(v) => set({ pictureRound: v === "on" })}
      />
      <Segmented<"open" | "family">
        name="md-content"
        legend={t("md.setup.content")}
        value={opts.family ? "family" : "open"}
        options={[
          { value: "open", label: t("md.setup.unrestricted") },
          { value: "family", label: t("md.setup.family") },
        ]}
        onChange={(v) => set({ family: v === "family" })}
      />
      <Segmented<number>
        name="md-answer"
        legend={t("md.setup.answerClock")}
        value={opts.answerSeconds}
        options={ANSWER_SECONDS.map((n) => ({ value: n, label: secs(n) }))}
        onChange={(answerSeconds) => set({ answerSeconds })}
      />
      <Segmented<number>
        name="md-twist"
        legend={t("md.setup.twistClock")}
        value={opts.twistSeconds}
        options={TWIST_SECONDS.map((n) => ({ value: n, label: secs(n) }))}
        onChange={(twistSeconds) => set({ twistSeconds })}
      />
      <Segmented<number>
        name="md-vote"
        legend={t("md.setup.voteClock")}
        value={opts.voteSeconds}
        options={VOTE_SECONDS.map((n) => ({ value: n, label: secs(n) }))}
        onChange={(voteSeconds) => set({ voteSeconds })}
      />
      <p className="status local-help">
        {opts.family ? t("md.setup.familyHelp") : t("md.setup.unrestrictedHelp")}{" "}
        {t("md.setup.help", { min: minutesFor(opts, onlineCount) })}
      </p>
    </div>
  );
}
