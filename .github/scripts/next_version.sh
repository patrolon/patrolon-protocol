#!/usr/bin/env bash
# Prints the version to release from HEAD, or nothing. The patch number goes up
# when a commit since the newest tag changes what is shipped.
set -euo pipefail

latest="$(git tag --list 'v*' --sort=-v:refname | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | head -n 1 || true)"
if [ -z "$latest" ]; then
  echo v0.0.1
  exit 0
fi

# Empty when HEAD is the tagged commit or older, so a rerun of an old run never
# releases old code as a new version.
subjects="$(git log --format=%s "$latest..HEAD")"
if grep -qE '^(feat|fix|perf|refactor|revert)(\([^)]*\))?!?:|^[a-z]+(\([^)]*\))?!:|^(build|chore|fix)\(deps\)' <<<"$subjects"; then
  IFS=. read -r major minor patch <<<"${latest#v}"
  echo "v$major.$minor.$((patch + 1))"
fi
