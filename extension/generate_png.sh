#!/bin/bash

SCRIPT_DIR="$(dirname "$(readlink -f "$0")")"
cd "$SCRIPT_DIR"

# Install rsvg-convert with:
# sudo apt install librsvg2-bin
#
# For the icons to render with the correct "fat" font, install:
# sudo apt install fonts-dejavu fonts-ubuntu
# run:
# sudo fc-cache -fv
# To update font cache

rsvg-convert -w 48 -h 48 icon.svg -o ./icons/icon-48.png
rsvg-convert -w 96 -h 96 icon.svg -o ./icons/icon-96.png
rsvg-convert -w 128 -h 128 icon.svg -o ./icons/icon-128.png
rsvg-convert -w 256 -h 256 icon.svg -o ./icons/icon-256.png
rsvg-convert -w 512 -h 512 icon.svg -o ./icons/icon-512.png