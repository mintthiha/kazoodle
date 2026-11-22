import { QRCodeSVG } from "qrcode.react";
import { useT } from "../i18n";
import { joinLink } from "../nav/joinLink";
import "./joinQr.css";

interface Props {
  gameId: string;
  code: string;
  className?: string;
}

// A QR code that opens this game's join screen with the room code filled in.
// It is drawn black on a white tile even on the dark theme: plenty of phone
// cameras cannot read a light-on-dark QR code, and the white tile also gives
// it the quiet margin scanners need to find its edges.
//
// The link uses this page's own origin, so it only works for phones that can
// reach that address. A host on http://localhost gets a code no phone can
// open; on the LAN, open the page by the machine's network address instead.
export function JoinQr({ gameId, code, className }: Props) {
  const { t } = useT();
  return (
    <QRCodeSVG
      className={className ? `join-qr ${className}` : "join-qr"}
      value={joinLink(window.location.origin, gameId, code)}
      title={t("lobby.qrLabel", { code })}
      level="M"
      marginSize={2}
      bgColor="#ffffff"
      fgColor="#000000"
    />
  );
}
