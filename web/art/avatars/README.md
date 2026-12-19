# The avatars

The characters people pick on their profile, drawn in code as flat SVG cartoons.
Nothing here runs in the app: it only needs the pictures, which are checked in at
`web/src/avatars/art/`.

| File       | What is in it                                                 |
| ---------- | ------------------------------------------------------------- |
| `cast.mjs` | the characters, one function each, and their props            |
| `ink.mjs`  | the drawing kit: shapes, rubber-hose limbs, eyes, mouths, pen |
| `draw.mjs` | draws every character in every pose: offer, cheer, icon       |

## The look

Two earlier casts were 3D renders, and both read as AI art: glossy toys first,
then furry ones. So these are drawn like a felt-pen cartoon:

- one ink colour and one line weight for everything
- flat colour with a single hard shadow on the lower right; no gradients, no shine
- no circle is round and no two eyes match; something is wrong with every mouth
- one noise filter wobbles every line a little, the way a hand does

Keep it that way: no sparkle highlights in eyes, no blush cheeks, no soft shading.

## Drawing

Only Node is needed. From `web/`:

```bash
node art/avatars/draw.mjs          # straight into src/avatars/art
node art/avatars/draw.mjs /some/dir   # somewhere else, to look before replacing
```

Every picture is a 1000 × 1000 square with the feet on y = 925 (92.5% down),
which the profile stage and the login line-up both rely on. The icon is the same
drawing with its arms down, cropped by the `face` square in `CAST`.

## Adding one

1. Write its function in `cast.mjs`, following the look above, add it to `CAST`, and draw.
2. Add it to `web/src/avatars/cast.ts`, with a light colour unlike its own.
3. Give it a name and a line, in both languages, in `web/src/i18n/account.ts`.

The server needs no change: it stores whatever lowercase name it is given. The
row of faces (`.av-faces`) is laid out for eight.
