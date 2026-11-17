// Editing a ballot, on plain values. A ballot is role id -> player id, and the
// one rule is the server's: nobody holds two roles. These functions keep a
// draft inside that rule as the player taps, so what the phone saves is never
// refused. The server checks it again anyway (ballot.go).

export type Ballot = Record<string, string>;

/** The role this player holds on the ballot, if any. */
export function roleHeldBy(ballot: Ballot, playerId: string): string | undefined {
  return Object.keys(ballot).find((roleId) => ballot[roleId] === playerId);
}

/** Give a role to a player, returning a new ballot.
 *
 * - If the player already holds another role, they move: that role is left
 *   open again. Tapping a "used" name is how you change your mind.
 * - If the role already had that player, the tap takes them off it. */
export function assign(ballot: Ballot, roleId: string, playerId: string): Ballot {
  const next: Ballot = {};
  for (const [role, player] of Object.entries(ballot)) {
    if (role !== roleId && player !== playerId) next[role] = player;
  }
  if (ballot[roleId] !== playerId) next[roleId] = playerId;
  return next;
}

/** The first role with nobody on it, in the order given. */
export function firstOpenRole(roleIds: readonly string[], ballot: Ballot): string | undefined {
  return roleIds.find((roleId) => !ballot[roleId]);
}

/** How many of these roles have someone on them. */
export function filledCount(roleIds: readonly string[], ballot: Ballot): number {
  return roleIds.filter((roleId) => ballot[roleId]).length;
}
