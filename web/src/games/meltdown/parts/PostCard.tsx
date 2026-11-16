import type { ReactNode } from "react";
import { useT } from "../../../i18n";
import { Platform, TwistSlot, type Picture, type Scenario } from "../gen/meltdown_pb";
import { PictureView } from "./PictureView";

// One post, dressed up as the made-up website its scenario names. The same
// component draws the vote, the reveal, the final gallery and the live preview
// while a phone is typing its twist.
//
// Everything on it comes from data: the platform decides the look, the
// scenario's slot decides where the twist sits, and its kicker, lead and stars
// fill in the rest. So a new scenario on an existing platform needs nothing
// here.
//
// The original words are always shown exactly as they were typed, in quotes
// where the platform would quote them. That is the joke: they never changed.

interface Props {
  scenario: Scenario;
  answer: string;
  picture?: Picture;
  twist: string;
  /** The post's letter on the ballot, when it has one. */
  letter?: string;
  /** True while a phone is still typing: an empty twist shows the placeholder. */
  draft?: boolean;
  className?: string;
}

/** A small deterministic number from text, for the fake like and view counts.
 * The same post always shows the same numbers on every screen. */
function fakeCount(text: string, max: number): number {
  let h = 2166136261;
  for (const ch of text) h = Math.imul(h ^ ch.codePointAt(0)!, 16777619);
  return (h >>> 0) % max;
}

export function PostCard({ scenario, answer, picture, twist, letter, draft = false, className = "" }: Props) {
  const { t } = useT();
  const shownTwist = twist || (draft ? scenario.placeholder || "…" : "");
  const twistNode = (
    <span className="md-twist" data-empty={draft && !twist}>
      {shownTwist}
    </span>
  );
  const seed = `${scenario.id}${answer}${twist}${picture?.id ?? ""}`;
  const quote = <q className="md-words">{answer}</q>;
  const lead = scenario.lead ? <p className="md-lead">{scenario.lead}</p> : null;

  let body: ReactNode;
  switch (scenario.platform) {
    case Platform.SOCIAL:
      body = (
        <>
          {scenario.slot === TwistSlot.UNSPECIFIED && twistNode && (
            <div className="md-social-parent">
              <span className="md-small">{scenario.kicker}</span>
              <p>{twistNode}</p>
            </div>
          )}
          <header className="md-social-head">
            <span className="md-social-avatar" aria-hidden="true" />
            <span className="md-social-name">
              {scenario.slot === TwistSlot.AUTHOR ? twistNode : t("md.post.anon")}
            </span>
            <span className="md-small">{t("md.post.handle", { n: 1000 + fakeCount(seed, 9000) })}</span>
          </header>
          <p className="md-social-text">
            {answer}
            {scenario.slot === TwistSlot.TAG && <> {twistNode}</>}
          </p>
          <footer className="md-social-foot md-small" aria-hidden="true">
            <span>♡ {fakeCount(seed + "l", 9000)}</span>
            <span>↻ {fakeCount(seed + "r", 900)}</span>
            <span>💬 {fakeCount(seed + "c", 300)}</span>
          </footer>
        </>
      );
      break;

    case Platform.NEWS:
      body = (
        <>
          {scenario.kicker && <span className="md-news-kicker">{scenario.kicker}</span>}
          <h3 className="md-news-headline">{twistNode}</h3>
          {lead}
          {quote}
        </>
      );
      break;

    case Platform.VIDEO:
      body = (
        <>
          <div className="md-video-frame">
            <span className="md-video-play" aria-hidden="true" />
            {scenario.kicker && <span className="md-video-badge">{scenario.kicker}</span>}
            {/* No kicker: the words were said in the video, so they are its
                subtitles. With one, they are a comment under it. */}
            {!scenario.kicker && <span className="md-video-subtitle">{answer}</span>}
          </div>
          <h3 className="md-video-title">{twistNode}</h3>
          <p className="md-small">{t("md.post.views", { n: fakeCount(seed, 990) + 10 })}</p>
          {scenario.kicker && (
            <p className="md-video-comment">
              <span className="md-social-avatar" aria-hidden="true" />
              <span>{answer}</span>
            </p>
          )}
        </>
      );
      break;

    case Platform.FORUM:
      body = (
        <>
          <h3 className="md-forum-question">{twistNode}</h3>
          <div className="md-forum-answer">
            <span className="md-forum-votes" aria-hidden="true">
              ▲<br />
              {fakeCount(seed, 4000)}
            </span>
            <div>
              {scenario.kicker && <span className="md-forum-tag">✔ {scenario.kicker}</span>}
              <p>{answer}</p>
            </div>
          </div>
        </>
      );
      break;

    case Platform.REVIEW:
      body = (
        <>
          <h3 className="md-review-product">{twistNode}</h3>
          <p className="md-review-stars" aria-label={t("md.post.stars", { n: scenario.stars })}>
            {"★".repeat(scenario.stars)}
            <span>{"★".repeat(5 - scenario.stars)}</span>
          </p>
          {scenario.kicker && <span className="md-small md-review-badge">{scenario.kicker}</span>}
          {quote}
        </>
      );
      break;

    case Platform.JOB:
    case Platform.DATING:
      body = (
        <>
          <div className="md-profile-head">
            <span className="md-profile-photo" aria-hidden="true">
              {scenario.platform === Platform.DATING ? "♥" : ""}
            </span>
            <div>
              {scenario.kicker && <span className="md-small">{scenario.kicker}</span>}
              <h3 className="md-profile-title">{twistNode}</h3>
            </div>
          </div>
          {lead}
          {quote}
        </>
      );
      break;

    case Platform.CHAT:
      body = (
        <>
          <header className="md-chat-head">
            <span className="md-social-avatar" aria-hidden="true" />
            <div>
              {scenario.kicker && <span className="md-small">{scenario.kicker}</span>}
              <h3 className="md-chat-name">{twistNode}</h3>
            </div>
          </header>
          <p className="md-chat-bubble">{answer}</p>
          <p className="md-small md-chat-status">{t("md.post.delivered")}</p>
        </>
      );
      break;

    case Platform.NEIGHBOURS:
      body = (
        <>
          {scenario.kicker && <span className="md-board-tag">{scenario.kicker}</span>}
          <h3 className="md-board-title">{twistNode}</h3>
          {lead}
          <p className="md-board-reply">{answer}</p>
        </>
      );
      break;

    case Platform.RECIPE:
      body = (
        <>
          {scenario.kicker && <span className="md-small">{scenario.kicker}</span>}
          <h3 className="md-recipe-title">{twistNode}</h3>
          <p className="md-small" aria-hidden="true">
            {t("md.post.minutes", { n: 5 + fakeCount(seed, 55) })}
          </p>
          {lead}
          {quote}
        </>
      );
      break;

    case Platform.WIKI:
      body = (
        <>
          <h3 className="md-wiki-title">{twistNode}</h3>
          {scenario.kicker && <p className="md-small md-wiki-from">{scenario.kicker}</p>}
          {lead}
          <blockquote className="md-wiki-quote">{answer}</blockquote>
        </>
      );
      break;

    case Platform.PHOTO:
      body = (
        <>
          {picture && <PictureView picture={picture} />}
          {scenario.kicker && <span className="md-photo-badge">{scenario.kicker}</span>}
          <p className="md-photo-caption">
            <b>{t("md.post.anon")}</b> {twistNode}
          </p>
        </>
      );
      break;

    default:
      body = (
        <>
          <h3>{twistNode}</h3>
          {quote}
        </>
      );
  }

  return (
    <article className={`md-post ${className}`} data-platform={Platform[scenario.platform]?.toLowerCase()}>
      <header className="md-post-site">
        <span>{scenario.site}</span>
        {letter && <span className="md-post-letter">{letter}</span>}
      </header>
      <div className="md-post-body">{body}</div>
    </article>
  );
}
