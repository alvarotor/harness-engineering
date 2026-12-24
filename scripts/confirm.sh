#!/bin/sh
# Confirmation for deploys and destructive make targets (`ARCHITECTURE.md` §6). Usage: confirm.sh <expected>
# At a terminal: the person types <expected>. Without one: runs only when CI=true (set by GitHub Actions).
# Limit: anything can set CI=true, or run this under a pseudo-terminal and type the name. This guards against typos and accidents; it is not a security control.
set -eu
expected=${1:?usage: confirm.sh <expected>}
if [ -t 0 ]; then
  printf 'Type %s to continue: ' "$expected" >&2
  IFS= read -r answer || answer=
  [ "$answer" = "$expected" ] || { echo "confirm: aborted, '$expected' was not typed" >&2; exit 1; }
  exit 0
fi
[ "${CI:-}" = true ] && exit 0
echo "confirm: no terminal and CI is not true; refusing to run '$expected'" >&2
exit 1
