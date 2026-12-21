#!/usr/bin/env bash
# Sync release version across app metadata (run before tagging).
set -euo pipefail

version="${1:?usage: set-version.sh <semver>}"
if ! [[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$ ]]; then
  echo "invalid semver: $version" >&2
  exit 1
fi

root="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$root"

perl -i -pe "s/const Version = \".*\"/const Version = \"$version\"/" internal/version/version.go
perl -i -pe "s/\"productVersion\": \".*\"/\"productVersion\": \"$version\"/" wails.json
perl -i -pe "s/^  version: .*/  version: \"$version\"/" build/config.yml

echo "version set to $version"