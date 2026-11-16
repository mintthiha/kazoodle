import type { CSSProperties } from "react";
import type { Picture } from "../gen/meltdown_pb";

// One picture-round picture. The catalogue's pictures are a backdrop and a few
// large emoji placed by percentage (see server pictures.go), so they scale
// with the box: positions are a share of its size, and each emoji's size a
// share of its width (cqw, from the container-type on .md-picture). A picture
// with a url is a real image instead.
export function PictureView({ picture, className = "" }: { picture: Picture; className?: string }) {
  if (picture.url) {
    return <img className={`md-picture ${className}`} src={picture.url} alt={picture.alt} />;
  }
  return (
    <div
      className={`md-picture ${className}`}
      role="img"
      aria-label={picture.alt}
      style={{ "--sky": picture.sky, "--ground": picture.ground } as CSSProperties}
    >
      {picture.stickers.map((s, i) => (
        <span
          key={i}
          className="md-sticker"
          aria-hidden="true"
          style={
            {
              left: `${s.x}%`,
              top: `${s.y}%`,
              fontSize: `${s.size}cqw`,
              transform: `translate(-50%, -50%) rotate(${s.rotate}deg) scaleX(${s.flip ? -1 : 1})`,
            } as CSSProperties
          }
        >
          {s.glyph}
        </span>
      ))}
    </div>
  );
}
