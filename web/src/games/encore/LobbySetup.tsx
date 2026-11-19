import { useT } from "../../i18n";
import { Segmented } from "../../screens/Segmented";
import type { LobbySetupProps } from "../registry";
import { PACES, decodeStartOptions, encodeStartOptions, type Pace } from "./messages";
import { minutesFor } from "./rules";

// Encore House's season setup. The host gets the controls; everyone else a
// read-out of the host's pick.
export function EncoreLobbySetup({ value, onChange, onlineCount }: LobbySetupProps) {
  const { t } = useT();
  const opts = decodeStartOptions(value);
  const pace = (p: Pace) => t(`eh.setup.pace.${p}`);

  if (!onChange) {
    return (
      <dl className="setup-readout">
        <div>
          <dt>{t("eh.setup.pace")}</dt>
          <dd>{pace(opts.pace)}</dd>
        </div>
      </dl>
    );
  }

  // The estimate is for the table as it stands, or the smallest one that can
  // play while people are still joining.
  const players = Math.min(Math.max(onlineCount, 3), 12);
  return (
    <div className="eh-setup">
      <Segmented<Pace>
        name="eh-pace"
        legend={t("eh.setup.pace")}
        value={opts.pace}
        options={PACES.map((p) => ({ value: p, label: pace(p) }))}
        onChange={(p) => onChange(encodeStartOptions({ pace: p }))}
      />
      <p className="status local-help">{t("eh.setup.help", { min: minutesFor(opts, players), n: players })}</p>
    </div>
  );
}
