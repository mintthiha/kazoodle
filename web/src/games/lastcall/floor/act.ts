import type { MessageKey } from "../../../i18n";
import type { Move } from "../messages";
import type { FloorStep } from "../gen/lastcall_pb";
import type { View } from "../view";
import type { People } from "../parts/people";

/** What every challenge screen on a phone is handed. */
export interface ActProps {
  step: FloorStep;
  view: View;
  people: People;
  /** Seconds left, for sending what is on screen as time runs out. */
  left: number | null;
  /** Something was sent and the server has not answered yet. */
  sending: boolean;
  errorKey: MessageKey | null;
  onMove: (move: Move) => void;
}
