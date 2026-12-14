import { describe, expect, it } from "vitest";
import { httpOrigin } from "./serverUrl";

describe("httpOrigin", () => {
  it.each([
    ["ws://localhost:8080/ws", "http://localhost:8080"],
    ["wss://play.example/ws", "https://play.example"],
    ["wss://ws.example:9000/some/ws", "https://ws.example:9000"],
  ])("turns %s into %s", (ws, want) => {
    expect(httpOrigin(ws)).toBe(want);
  });
});
