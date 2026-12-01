# The Linux test machine used by scripts/linux-test.sh: Go, zsh, bash and an
# ordinary user (a root user ignores file permissions and would hide failures).
# fish is left out on purpose; it is only tested on the Macs.
ARG IMAGE=golang:1.26-bookworm
FROM ${IMAGE}
RUN apt-get update \
 && apt-get install --yes --no-install-recommends zsh \
 && rm -rf /var/lib/apt/lists/* \
 && useradd --create-home --uid 1000 tester \
 && mkdir /cache && chown tester /cache
USER tester
# /cache is a Docker volume, so modules and compiled code survive between runs.
ENV HOME=/home/tester GOFLAGS=-buildvcs=false GOCACHE=/cache/build GOMODCACHE=/cache/mod
