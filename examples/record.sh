#!/bin/sh
# Records the example in the current directory as site/static/demos/<path>.gif.
# Usage: cd examples/<group>/<name> && ../../record.sh
set -e

WORKSPACE=$(cd "$(dirname "$0")/.." && pwd)
REL=${PWD#"$WORKSPACE/examples/"}
GIF="$WORKSPACE/site/static/demos/$REL.gif"
mkdir -p "$(dirname "$GIF")"
make -s -C "$WORKSPACE" "$WORKSPACE/.bin/asciinema" "$WORKSPACE/.bin/agg"

rm -f "$WORKSPACE/.bin/demo.cast"
FORCE_COLOR=3 COLORTERM=truecolor TERM=xterm-256color \
"$WORKSPACE/.bin/asciinema" rec \
    --command "go run main.go" \
    --capture-input \
    --window-size "${TUI_RECORD_SIZE:-80x24}" \
    "$WORKSPACE/.bin/demo.cast"
DIR=$PWD
ANIMATE=1
while [ "$DIR" != "$WORKSPACE" ] && [ "$DIR" != / ]; do
    if [ -f "$DIR/.animate" ]; then
        break
    fi
    if [ -f "$DIR/.noanimate" ]; then
        ANIMATE=0
        break
    fi
    DIR=$(dirname "$DIR")
done

if [ "$ANIMATE" -eq 0 ]; then
    "$WORKSPACE/.bin/agg" --select 100% "$WORKSPACE/.bin/demo.cast" "$GIF"
else
    "$WORKSPACE/.bin/agg" "$WORKSPACE/.bin/demo.cast" "$GIF"
fi
rm -f "$WORKSPACE/.bin/demo.cast"

if [ ! -f README.md ]; then
    UP=..
    for _ in $(echo "$REL" | tr '/' ' '); do UP=$UP/..; done
    printf '# %s\n\n![demo](%s/site/static/demos/%s.gif)\n' "$(basename "$PWD")" "$UP" "$REL" > README.md
fi
