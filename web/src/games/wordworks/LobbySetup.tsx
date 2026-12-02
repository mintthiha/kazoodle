import { useT } from "../../i18n";
import { Segmented } from "../../screens/Segmented";
import type { LobbySetupProps } from "../registry";
import {
  ANSWER_SECONDS,
  MAX_TILES,
  MIN_WORDS,
  POOL_SIZES,
  PROMPT_COUNTS,
  VOTE_SECONDS,
  WARMUP_SECONDS,
  WIN_BONUSES,
  decodeStartOptions,
  encodeStartOptions,
  type MatchOptions,
} from "./messages";
import { minutesFor } from "./rules";

/** The on/off settings under "More settings", in the order shown. */
const SWITCHES = [
  ["helpers", "ww.setup.helpers"],
  ["consumeTiles", "ww.setup.consume"],
  ["wordCredit", "ww.setup.wordCredit"],
  ["teamBonus", "ww.setup.teamBonus"],
  ["tieBonus", "ww.setup.tieBonus"],
  ["autoSubmit", "ww.setup.autoSubmit"],
  ["voteChanges", "ww.setup.voteChanges"],
  ["namedAnswers", "ww.setup.named"],
] as const;

// WordWorks' match setup. The host gets the controls, with the ones most
// tables never touch folded under "More settings"; everyone else gets a
// read-out of the host's picks.
export function WordworksLobbySetup({ value, onChange, onlineCount }: LobbySetupProps) {
  const { t } = useT();
  const opts = decodeStartOptions(value);
  const secs = (n: number) => t("ww.setup.seconds", { n });
  const onOff = (on: boolean) => (on ? t("ww.setup.on") : t("ww.setup.off"));
  const content = (family: boolean) => (family ? t("ww.setup.family") : t("ww.setup.unrestricted"));

  if (!onChange) {
    const rows: [string, string][] = [
      [t("ww.setup.prompts"), String(opts.promptsPerRound)],
      [t("ww.setup.content"), content(opts.family)],
      [t("ww.setup.clocks"), `${secs(opts.warmupSeconds)} · ${secs(opts.answerSeconds)} · ${secs(opts.voteSeconds)}`],
      [t("ww.setup.poolSize"), String(opts.poolSize)],
      [t("ww.setup.maxTiles"), String(opts.maxAnswerTiles)],
      ...SWITCHES.map(([k, label]): [string, string] => [t(label), onOff(opts[k])]),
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
  const numbers = (name: string, legend: string, presets: readonly number[], value: number, label: (n: number) => string, pick: (n: number) => void) => (
    <Segmented<number>
      name={name}
      legend={legend}
      value={value}
      options={presets.map((n) => ({ value: n, label: label(n) }))}
      onChange={pick}
    />
  );

  return (
    <div className="ww-setup">
      {numbers("ww-prompts", t("ww.setup.prompts"), PROMPT_COUNTS, opts.promptsPerRound, String, (promptsPerRound) => set({ promptsPerRound }))}
      <Segmented<"open" | "family">
        name="ww-content"
        legend={t("ww.setup.content")}
        value={opts.family ? "family" : "open"}
        options={[
          { value: "open", label: t("ww.setup.unrestricted") },
          { value: "family", label: t("ww.setup.family") },
        ]}
        onChange={(v) => set({ family: v === "family" })}
      />
      {numbers("ww-warmup", t("ww.setup.warmupClock"), WARMUP_SECONDS, opts.warmupSeconds, secs, (warmupSeconds) => set({ warmupSeconds }))}
      {numbers("ww-answer", t("ww.setup.answerClock"), ANSWER_SECONDS, opts.answerSeconds, secs, (answerSeconds) => set({ answerSeconds }))}
      {numbers("ww-vote", t("ww.setup.voteClock"), VOTE_SECONDS, opts.voteSeconds, secs, (voteSeconds) => set({ voteSeconds }))}
      <p className="status local-help">
        {opts.family ? t("ww.setup.familyHelp") : t("ww.setup.unrestrictedHelp")}{" "}
        {t("ww.setup.help", { min: minutesFor(opts, onlineCount) })}
      </p>
      <details className="ww-setup-more">
        <summary>{t("ww.setup.more")}</summary>
        <div className="ww-setup">
          {numbers("ww-pool", t("ww.setup.poolSize"), POOL_SIZES, opts.poolSize, String, (poolSize) => set({ poolSize }))}
          {numbers("ww-max", t("ww.setup.maxTiles"), MAX_TILES, opts.maxAnswerTiles, String, (maxAnswerTiles) => set({ maxAnswerTiles }))}
          {numbers("ww-words", t("ww.setup.minWords"), MIN_WORDS, opts.minWarmupWords, String, (minWarmupWords) => set({ minWarmupWords }))}
          {numbers("ww-win", t("ww.setup.winBonus"), WIN_BONUSES, opts.winBonus, String, (winBonus) => set({ winBonus }))}
          {SWITCHES.map(([key, label]) => (
            <Segmented<"on" | "off">
              key={key}
              name={`ww-${key}`}
              legend={t(label)}
              value={opts[key] ? "on" : "off"}
              options={[
                { value: "on", label: t("ww.setup.on") },
                { value: "off", label: t("ww.setup.off") },
              ]}
              onChange={(v) => set({ [key]: v === "on" })}
            />
          ))}
        </div>
      </details>
    </div>
  );
}
