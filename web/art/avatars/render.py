"""Models and renders the avatars. See README.md.

    python render.py OUT_DIR [--draft] [--only duck,cat] [--pose offer,cheer,icon]
"""

import argparse
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

import clay
from cast import CAST

POSES = ("offer", "cheer", "icon")


def main():
    """Renders every requested character in every requested pose."""
    a = argparse.ArgumentParser()
    a.add_argument("out")
    a.add_argument("--draft", action="store_true", help="small and quick")
    a.add_argument("--only", default=",".join(CAST))
    a.add_argument("--pose", default=",".join(POSES))
    args = a.parse_args()
    os.makedirs(args.out, exist_ok=True)
    scale, samples = (0.4, 48) if args.draft else (1, 256)

    for name in args.only.split(","):
        for pose in args.pose.split(","):
            clay.reset()
            aim, height = CAST[name](pose)
            path = os.path.abspath(os.path.join(args.out, f"{name}-{pose}.png"))
            if pose == "icon":
                side = int(512 * scale)
                clay.shoot(path, (side, side), aim, height, samples)
            else:
                # The same frame for everyone, with their feet on the same line,
                # so the characters can stand in a row.
                clay.shoot(path, (int(1200 * scale), int(1200 * scale)), (0, 0, 1.42), 3.6, samples)
            print("rendered", name, pose, flush=True)


if __name__ == "__main__":
    main()
