#!/usr/bin/env bash
# Runs build, vet and the tests in a Linux container, the way the Linux job in
# .github/workflows/test.yml does. Needs a running Docker. Nothing in your
# checkout or home folder is touched: the files git knows about (committed or
# not, never ignored ones) are streamed into the container, so no folder has to
# be shared with Docker.
#
#   scripts/linux-test.sh                  # everything
#   scripts/linux-test.sh ./cmd -run Shell # extra arguments go to go test
#
# GO_IMAGE picks the Go version (default golang:1.26-bookworm, the oldest
# supported). Only zsh and bash are installed; fish is not tested on Linux.
# Modules and compiled code are kept in the Docker volume envset-go-cache;
# `docker volume rm envset-go-cache` starts from scratch.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

docker build --quiet --tag envset-linux-test \
  --build-arg "IMAGE=${GO_IMAGE:-golang:1.26-bookworm}" scripts/linux >/dev/null

git ls-files -co --exclude-standard -z | tar --no-xattrs --null -T - -cf - |
  docker run --rm --interactive --volume envset-go-cache:/cache \
    --env ENVSET_TEST_REQUIRE_SHELLS=zsh,bash \
    envset-linux-test bash -euc '
      mkdir "$HOME/work" && cd "$HOME/work"
      tar -xf -
      go version && uname -sm
      for shell in zsh bash; do "$shell" --version | head -n 1; done
      go build ./...
      go vet ./...
      if [ "$#" -eq 0 ]; then set -- ./...; fi
      go test -race -count=1 "$@"
      make build
      [[ $(output/envset version) == *"linux/$(go env GOARCH)"* ]]
    ' _ "$@"
