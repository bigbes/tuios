#!/bin/sh
set -eu

commit=$(git rev-parse --verify "${1:-HEAD}^{commit}")
base=$(git describe --tags --abbrev=0 --match 'v[0-9]*.[0-9]*.[0-9]*' --exclude '*.*.*.*' --exclude '*[!v0-9.]*' "$commit")
if ! printf '%s\n' "$base" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$'; then
    printf 'Not an upstream TUIOS release tag: %s\n' "$base" >&2
    exit 1
fi
count=$(git rev-list --count "$base..$commit")
printf '%s.%s\n' "$base" "$count"
