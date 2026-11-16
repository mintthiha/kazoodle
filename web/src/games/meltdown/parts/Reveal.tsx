import type { CSSProperties } from "react";
import { useT } from "../../../i18n";
import type { FinalResult, PostResult } from "../gen/meltdown_pb";
import type { People } from "./people";
import { PostCard } from "./PostCard";
import { Credits } from "./small";
import { Standings } from "./Standings";

// The reveals, shared by phone and TV: a round's results and the final screen.
// The stylesheet decides how big things are and how they arrive.

/** One revealed post: the original question, the post, who was behind it. */
export function RevealedPost({ result, people, index = 0 }: { result: PostResult; people: People; index?: number }) {
  const { t } = useT();
  const post = result.post!;
  return (
    <section className="md-reveal" data-best={result.bestBurn} style={{ "--i": index } as CSSProperties}>
      {result.question && (
        <p className="md-reveal-question">
          <span className="md-small">{t("md.reveal.asked")}</span> {result.question}
        </p>
      )}
      <div className="md-reveal-card">
        <PostCard scenario={post.scenario!} answer={post.answer} picture={post.picture} twist={post.twist} />
        {result.bestBurn && <span className="md-stamp">{t("md.reveal.bestBurn")}</span>}
      </div>
      <p className="md-votes num">{t("md.votes", { n: result.votes })}</p>
      <Credits result={result} people={people} />
    </section>
  );
}

/** The final screen: winners, the standings with each round's points, the
 * Best Burn of the match, and the gallery of the posts people liked most. */
export function FinalBoard({ final, people }: { final: FinalResult; people: People }) {
  const { t } = useT();
  const names = final.winnerIds.map(people.nameFor);
  let headline: string;
  if (names.length === 0) headline = t("md.final.nobody");
  else if (names.length === 1) headline = t("md.final.winner", { name: names[0] });
  else headline = t("md.final.tie", { names: people.list(names) });

  return (
    <div className="md-final">
      <header className="md-final-head">
        {final.endedEarly && <p className="status">{t("md.final.early")}</p>}
        <h1 className="md-final-title">{headline}</h1>
      </header>
      <Standings standings={final.standings} people={people} breakdown />
      {final.bestBurn && (
        <section className="md-final-best">
          <h2>{t("md.final.bestBurn")}</h2>
          <RevealedPost result={final.bestBurn} people={people} />
        </section>
      )}
      {final.gallery.length > 1 && (
        <section className="md-final-gallery">
          <h2>{t("md.final.gallery")}</h2>
          <div className="md-gallery">
            {final.gallery.slice(1).map((r, i) => (
              <RevealedPost key={`${r.round}:${r.post?.id}`} result={r} people={people} index={i} />
            ))}
          </div>
        </section>
      )}
    </div>
  );
}
