# The avatars

The characters people pick on their profile, modelled in code and rendered with
[Blender](https://www.blender.org). Nothing here runs in the app: it only needs
the pictures, which are checked in at `web/src/avatars/art/`.

| File        | What is in it                                             |
| ----------- | --------------------------------------------------------- |
| `cast.py`   | the characters, one function each                         |
| `props.py`  | what they hold                                            |
| `clay.py`   | the modelling kit: shapes, fur, eyes, teeth, the lights   |
| `render.py` | renders every character in every pose: offer, cheer, icon |

## The look

They all take after Blinky. Smooth, glossy toys with black bead eyes and pink cheeks
look like stock art, so:

- one lumpy body each, covered in `fur`; hats and scarves are `felt`
- nothing shines except the eyes
- eyes are far too big, and rarely look the same way
- something is always wrong with the mouth

Fur is the thing to watch: a mouth needs `parting` and enough `lift`, or it is
buried.

## Rendering

Blender comes as a Python package, so there is nothing else to install. bpy 5.3
needs Python 3.13. From this folder, in Git Bash:

```bash
python -m venv ~/bpy && ~/bpy/Scripts/python -m pip install bpy
~/bpy/Scripts/python render.py out --draft --only duck   # small and quick, to look at
~/bpy/Scripts/python render.py out                       # all of them, full size: ten minutes
```

A graphics card is used if there is one. Then shrink the results into the app,
which needs `ffmpeg`:

```bash
for f in out/*.png; do
  name=$(basename "$f" .png)
  case $name in *-icon) size=192 ;; *) size=1000 ;; esac
  ffmpeg -y -i "$f" -vf "scale=$size:$size:flags=lanczos" -c:v libwebp -quality 84 \
    -compression_level 6 "../../src/avatars/art/$name.webp"
done
rm -r out
```

## Adding one

1. Write its function in `cast.py`, following the look above, add it to `CAST`, and render it.
2. Add it to `web/src/avatars/cast.ts`, with a light colour unlike its own.
3. Give it a name and a line, in both languages, in `web/src/i18n/account.ts`.

The server needs no change: it stores whatever lowercase name it is given. The
row of faces (`.av-faces`) is laid out for eight.
