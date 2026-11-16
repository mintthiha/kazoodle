import { create, type MessageInitShape } from "@bufbuild/protobuf";
import { describe, expect, it } from "vitest";
import { ShirtsServerMessageSchema, type ShirtsServerMessage } from "./gen/shirts_pb";
import { decodeStartOptions, encodeStartOptions } from "./messages";
import { fold, isPlaying, type View } from "./view";

type Body = MessageInitShape<typeof ShirtsServerMessageSchema>["body"];

const msg = (body: Body): ShirtsServerMessage => create(ShirtsServerMessageSchema, { body });

const intro = (round: number, final = false) =>
  msg({ case: "roundIntro", value: { round, rounds: 2, final, seconds: 5, playerIds: ["p1", "p2", "p3"] } });

const shirt = (id: string, slogan = `slogan ${id}`) => ({ id, slogan, drawing: { strokes: [] }, layout: {} });

const play = (...msgs: ShirtsServerMessage[]): View | null => msgs.reduce<View | null>(fold, null);

describe("fold", () => {
  it("ignores everything before the first round", () => {
    expect(play(msg({ case: "voteProgress", value: { voted: 1, total: 3 } }))).toBeNull();
  });

  it("walks the creation phases, collecting this phone's own work", () => {
    let v = play(intro(1));
    expect(v).toMatchObject({ stage: "intro", clockKey: "1:intro" });
    expect(isPlaying(v!, "p2")).toBe(true);
    expect(isPlaying(v!, "late")).toBe(false);

    v = fold(v, msg({ case: "drawPhase", value: { round: 1, count: 3, seconds: 180, secondsEach: 60 } }));
    expect(v).toMatchObject({ stage: "draw", drawCount: 3, seconds: 180, clockKey: "1:draw" });
    v = fold(v, msg({ case: "yourDrawing", value: { done: 0, ideas: ["cat", "taco", "moon"] } }));
    v = fold(v, msg({ case: "yourDrawing", value: { done: 1, ideas: ["cat", "taco", "moon"], drawing: { strokes: [] } } }));
    expect(v).toMatchObject({ drawDone: 1, ideas: ["cat", "taco", "moon"] });
    expect(v!.myDrawings).toHaveLength(1);
    v = fold(v, msg({ case: "phaseProgress", value: { players: [{ playerId: "p1", count: 1 }] } }));
    expect(v!.progress).toHaveLength(1);

    v = fold(v, msg({ case: "sloganPhase", value: { round: 1, min: 4, max: 8, seconds: 90, maxLength: 50 } }));
    expect(v).toMatchObject({ stage: "slogans", sloganMin: 4, progress: [] });
    v = fold(v, msg({ case: "yourSlogan", value: { texts: ["a", "b"], done: false } }));
    expect(v!.mySlogans).toEqual(["a", "b"]);

    v = fold(v, msg({ case: "designPhase", value: { round: 1, seconds: 90, maxLength: 50 } }));
    v = fold(v, msg({ case: "yourHand", value: { drawings: [{ id: "d1" }], slogans: [{ id: "s1", text: "hi" }] } }));
    expect(v).toMatchObject({ stage: "design", clockKey: "1:design" });
    expect(v!.hand?.slogans[0].text).toBe("hi");
    v = fold(v, msg({ case: "yourShirt", value: { shirt: shirt("t1") } }));
    expect(v!.myShirt?.id).toBe("t1");
    expect(v!.shirts.t1.slogan).toBe("slogan t1");
  });

  it("runs a showdown, revealing makers only as shirts go out", () => {
    let v = play(
      intro(1),
      msg({ case: "gallery", value: { round: 1, shirts: [shirt("t2"), shirt("t1"), shirt("t3")] } }),
    );
    expect(v).toMatchObject({ stage: "gallery", lineup: ["t2", "t1", "t3"] });

    v = fold(v, msg({ case: "battlePhase", value: { battle: 1, battles: 2, championId: "t2", challengerId: "t1", seconds: 20 } }));
    v = fold(v, msg({ case: "yourVote", value: { shirtId: "t1" } }));
    v = fold(v, msg({ case: "voteProgress", value: { voted: 1, total: 3 } }));
    expect(v).toMatchObject({ stage: "battle", myVote: "t1", voted: 1, voters: 3, clockKey: "1:battle:1:false" });

    // A tie, then the rematch: a new clock, and the vote is open again.
    v = fold(v, msg({ case: "battleResult", value: { battle: 1, tied: true, seconds: 6 } }));
    expect(v!.credits).toEqual({});
    v = fold(v, msg({ case: "battlePhase", value: { battle: 1, battles: 2, championId: "t2", challengerId: "t1", rematch: true, seconds: 15 } }));
    expect(v).toMatchObject({ myVote: null, voted: 0, clockKey: "1:battle:1:true" });

    v = fold(v, msg({
      case: "battleResult",
      value: { battle: 1, winnerId: "t2", keptOnTie: true, loser: { shirtId: "t1", designerId: "p1", artistId: "p2", writerId: "p3" } },
    }));
    expect(v!.credits.t1.artistId).toBe("p2");
    expect(v!.credits.t2).toBeUndefined();
    expect(v!.clockKey).toBe("1:result:1:false:true");

    v = fold(v, msg({ case: "roundWinner", value: { round: 1, shirtId: "t2", wins: 2, credits: { shirtId: "t2", designerId: "p3" }, seconds: 10 } }));
    expect(v).toMatchObject({ stage: "roundWinner" });
    expect(v!.credits.t2.designerId).toBe("p3");

    // The next round keeps what has been seen, for the final.
    v = fold(v, intro(2));
    expect(v!.shirts.t2).toBeDefined();
    expect(v!.credits.t1).toBeDefined();
    expect(v).toMatchObject({ stage: "intro", lineup: [], winner: null });
  });

  it("keeps a showdown of one on its winner rather than a gallery", () => {
    const v = play(
      intro(1),
      msg({ case: "roundWinner", value: { round: 1, shirtId: "t1" } }),
      msg({ case: "gallery", value: { round: 1, shirts: [shirt("t1")] } }),
    );
    // The server sends the gallery first; either order must end on the winner
    // with the shirt known.
    const w = play(
      intro(1),
      msg({ case: "gallery", value: { round: 1, shirts: [shirt("t1")] } }),
      msg({ case: "roundWinner", value: { round: 1, shirtId: "t1" } }),
    );
    expect(v!.stage).toBe("roundWinner");
    expect(w!.stage).toBe("roundWinner");
    expect(w!.shirts.t1).toBeDefined();
  });

  it("ends on the final screen with every shirt and its makers", () => {
    const v = play(
      intro(3, true),
      msg({
        case: "finalResult",
        value: { championId: "t4", shirts: [shirt("t4"), shirt("t9")], credits: [{ shirtId: "t4" }, { shirtId: "t9" }] },
      }),
    );
    expect(v).toMatchObject({ stage: "final", clockKey: "final" });
    expect(Object.keys(v!.shirts)).toEqual(["t4", "t9"]);
    expect(Object.keys(v!.credits)).toEqual(["t4", "t9"]);
  });
});

describe("start options", () => {
  it("round-trips and falls back to the default on nonsense", () => {
    expect(decodeStartOptions(encodeStartOptions({ rounds: 1 }))).toEqual({ rounds: 1 });
    expect(decodeStartOptions("")).toEqual({ rounds: 2 });
    expect(decodeStartOptions("{not json")).toEqual({ rounds: 2 });
    expect(decodeStartOptions('{"rounds": 7}')).toEqual({ rounds: 2 });
  });
});
