import { describe, expect, it, vi } from "vitest";
import { createAuthClient } from "./auth";

/** A client whose server always gives this answer, and the fetch it used. */
function clientWith(answer: () => Response | Promise<Response>) {
  const fetchFn = vi.fn<typeof fetch>(async () => answer());
  return { client: createAuthClient("http://api.test", fetchFn), fetchFn };
}

const SAM = '{"account":{"id":"1","email":"sam@example.com","displayName":"Sam"}}';

describe("the account client", () => {
  it("sends a login as JSON, with the cookie", async () => {
    const { client, fetchFn } = clientWith(() => new Response(SAM));
    const res = await client.logIn("sam@example.com", "correct horse");

    expect(res).toMatchObject({ ok: true, account: { displayName: "Sam" } });
    const [url, init] = fetchFn.mock.calls[0];
    expect(url).toBe("http://api.test/auth/login");
    expect(init).toMatchObject({
      method: "POST",
      credentials: "include",
      headers: { "Content-Type": "application/json" },
    });
    expect(JSON.parse(String(init?.body))).toEqual({ email: "sam@example.com", password: "correct horse" });
  });

  it("sends the name when signing up", async () => {
    const { client, fetchFn } = clientWith(() => new Response(SAM, { status: 201 }));
    expect((await client.signUp("sam@example.com", "correct horse", "Sam")).ok).toBe(true);
    expect(JSON.parse(String(fetchFn.mock.calls[0][1]?.body))).toMatchObject({ displayName: "Sam" });
  });

  it("sends a picked avatar, and reads the changed account", async () => {
    const { client, fetchFn } = clientWith(() => new Response('{"account":{"id":"1","avatar":"duck"}}'));
    expect(await client.setAvatar("duck")).toMatchObject({ ok: true, account: { avatar: "duck" } });
    expect(fetchFn.mock.calls[0][0]).toBe("http://api.test/auth/avatar");
    expect(JSON.parse(String(fetchFn.mock.calls[0][1]?.body))).toEqual({ avatar: "duck" });
  });

  it("reads an empty reply as a guest", async () => {
    expect(await clientWith(() => new Response("{}")).client.me()).toEqual({ ok: true, account: null });
  });

  it("is a guest after logging out", async () => {
    const { client } = clientWith(() => new Response(null, { status: 204 }));
    expect(await client.logOut()).toEqual({ ok: true, account: null });
  });

  it("tolerates fields from a newer server", async () => {
    const { client } = clientWith(() => new Response('{"account":{"id":"1","shoeSize":"42"},"plan":"x"}'));
    expect(await client.me()).toMatchObject({ ok: true, account: { id: "1" } });
  });

  const failures: { name: string; answer: () => Response | Promise<Response>; code: string }[] = [
    {
      name: "the server's own code",
      answer: () => new Response('{"code":"email_taken","message":"Conflict"}', { status: 409 }),
      code: "email_taken",
    },
    { name: "a proxy's error page", answer: () => new Response("<h1>Bad gateway</h1>", { status: 502 }), code: "internal" },
    { name: "a success that is not JSON", answer: () => new Response("<h1>Hi</h1>"), code: "internal" },
    { name: "no answer", answer: () => Promise.reject(new TypeError("Failed to fetch")), code: "unreachable" },
  ];
  it.each(failures)("reports $name as $code", async ({ answer, code }) => {
    expect(await clientWith(answer).client.me()).toEqual({ ok: false, code });
  });
});
