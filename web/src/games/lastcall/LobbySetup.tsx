import { useT } from "../../i18n";
import { Segmented } from "../../screens/Segmented";
import type { LobbySetupProps } from "../registry";
import { CHALLENGES, MAX_ROUNDS, QUESTION_SECONDS, decodeStartOptions, encodeStartOptions, type MatchOptions } from "./messages";
import { challengeName, minutesFor } from "./rules";
import "./lastcall.css";

// Last Call's match setup. The host gets the controls, with the challenges
// folded away; everyone else gets a read-out of the host's picks.
export function LastcallLobbySetup({ value, onChange }: LobbySetupProps) {
  const { t } = useT();
  const opts = decodeStartOptions(value);
  const secs = (n: number) => t("lc.setup.seconds", { n });
  const on = CHALLENGES.filter((c) => !opts.disabled.includes(c));

  if (!onChange) {
    const names = on.length === CHALLENGES.length ? t("lc.setup.allOn") : on.map((c) => t(`lc.ch.${challengeName(c)}`)).join(", ");
    const rows: [string, string][] = [
      [t("lc.setup.rounds"), String(opts.maxRounds)],
      [t("lc.setup.clock"), secs(opts.questionSeconds)],
      [t("lc.setup.challenges"), names],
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
    <div className="lc-setup">
      <Segmented<number>
        name="lc-rounds"
        legend={t("lc.setup.rounds")}
        value={opts.maxRounds}
        options={MAX_ROUNDS.map((n) => ({ value: n, label: String(n) }))}
        onChange={(maxRounds) => set({ maxRounds })}
      />
      <Segmented<number>
        name="lc-clock"
        legend={t("lc.setup.clock")}
        value={opts.questionSeconds}
        options={QUESTION_SECONDS.map((n) => ({ value: n, label: secs(n) }))}
        onChange={(questionSeconds) => set({ questionSeconds })}
      />
      <p className="status local-help">{t("lc.setup.help", { min: minutesFor(opts) })}</p>
      <details className="lc-setup-more">
        <summary>{t("lc.setup.challenges")}</summary>
        <div className="lc-setup">
          {CHALLENGES.map((c) => (
            <Segmented<"on" | "off">
              key={c}
              name={`lc-ch-${c}`}
              legend={t(`lc.ch.${challengeName(c)}`)}
              value={on.includes(c) ? "on" : "off"}
              options={[
                { value: "on", label: t("lc.setup.on") },
                { value: "off", label: t("lc.setup.off") },
              ]}
              onChange={(v) => set({ disabled: v === "on" ? opts.disabled.filter((x) => x !== c) : [...opts.disabled, c] })}
            />
          ))}
          <p className="status">{t("lc.setup.challengesHelp")}</p>
        </div>
      </details>
    </div>
  );
}
