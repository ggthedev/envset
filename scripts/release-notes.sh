#!/usr/bin/env bash
# release-notes.sh <version> [binary...]
#
# Writes the Markdown notes of a release: what changed since the previous one,
# what it needs, and its known limitations. The content is the tag <version>, or
# HEAD while that tag doesn't exist. Give the built macOS binaries to include
# the Go version and the oldest macOS each one runs on. Preview:
#
#   scripts/release-notes.sh v0.2.0
set -euo pipefail

version=${1:?usage: release-notes.sh <version> [binary...]}
shift
here=$(cd "$(dirname "$0")" && pwd)
. "$here/commit-lib.sh"

target=HEAD
git rev-parse --quiet --verify "refs/tags/$version" >/dev/null && target="refs/tags/$version"
repo=${GITHUB_REPOSITORY:-$(git show "$target:go.mod" | sed -n 's#^module github.com/##p')}
url="https://github.com/$repo"

# The newest earlier release that this one contains.
previous=$(git tag --merged "$target" --sort=-v:refname |
  grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' |
  awk -v this="$version" '
    function key(v) { split(substr(v, 2), n, "."); return sprintf("%09d%09d%09d", n[1], n[2], n[3]) }
    key($0) "" < key(this) "" { print; exit }' || true)

# section <heading> <types...>: the commits of those types, oldest first.
# "breaking" selects commits marked "!", whatever their type.
section() {
  local heading=$1 c found="" label
  shift
  for c in $commits; do
    kind "$(git log -1 --format=%s "$c")"
    [ -z "$breaking" ] || type=breaking
    case " $* " in *" $type "*) ;; *) continue ;; esac
    [ -n "$found" ] || printf '\n### %s\n\n' "$heading"
    found=yes
    label=""
    [ -n "$scope" ] && label="**$scope:** "
    printf -- '- %s%s (%s)\n' "$label" "$desc" "$(git rev-parse --short "$c")"
  done
}

changes() {
  if [ -z "$previous" ]; then
    printf 'First release.\n'
    return
  fi
  printf '## What changed since %s\n' "$previous"
  commits=$(git rev-list --no-merges --reverse "$previous..$target")
  section "Breaking changes" breaking
  section "Features" feat
  section "Fixes" fix
  section "Performance" perf
  section "Documentation" docs
  section "Maintenance" refactor test ci build chore other
}

requirements() {
  [ $# -gt 0 ] || return 0
  printf '\n## Requirements\n\n'
  local bin arch minos go
  for bin in "$@"; do
    case $(lipo -archs "$bin") in
      x86_64) arch="Intel" ;;
      arm64) arch="Apple Silicon" ;;
      *) echo "release-notes: unknown architecture in $bin" >&2; return 1 ;;
    esac
    minos=$(otool -l "$bin" | awk '/LC_BUILD_VERSION/ { found = 1 } found && $1 == "minos" { print $2; exit }')
    [ -n "$minos" ] || { echo "release-notes: no minimum macOS in $bin" >&2; return 1; }
    printf -- '- %s: macOS %s or newer\n' "$arch" "$minos"
  done
  go=$(go version "$1" | awk '{ print $NF }')
  printf '\nBuilt with Go %s.\n' "${go#go}"
}

# Release pages show every line break, so join the README's wrapped lines.
unwrap() {
  awk '
    function flush() { if (text != "") print text; text = "" }
    /^[[:space:]]*$/ { flush(); print ""; next }
    /^[-*] /         { flush(); text = $0; next }
    { sub(/^[[:space:]]+/, ""); text = (text == "" ? $0 : text " " $0) }
    END { flush() }'
}

# The README's own list at this version. Its links are made to point at this
# version: both those to main and those relative to the repository.
limitations() {
  local list
  list=$(git show "$target:README.md" |
    awk '/^## / { on = ($0 == "## Limitations"); next } on' |
    unwrap |
    sed -E -e "s|/blob/main/|/blob/$version/|g" \
      -e "s|\]\(([A-Za-z0-9_./-]+(#[A-Za-z0-9_-]+)?)\)|]($url/blob/$version/\1)|g")
  if [ -n "$list" ]; then
    printf '\n## Known limitations\n%s\n' "$list"
  fi
}

install() {
  printf '\n## Install or update\n\n'
  printf 'Run the [install commands](%s/blob/%s/README.md#install), or from a clone: `make release`.\n' "$url" "$version"
}

{
  changes
  requirements "$@"
  install
  limitations
  if [ -n "$previous" ]; then
    printf '\n**Full changelog:** %s/compare/%s...%s\n' "$url" "$previous" "$version"
  fi
} | cat -s | quiet
