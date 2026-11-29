# envset

Safely add, list and remove environment variables in your shell startup files
(zsh, bash, fish and macOS `launchd`) without hand-editing them.

New here? The [tutorial](https://github.com/ggthedev/envset/blob/main/docs/TUTORIAL.md) takes about 10 minutes and uses a
throwaway home directory, so nothing on your machine changes.

## Why not `echo >> ~/.zshrc`

- **Right file:** `PATH` goes where scripts and cron see it, `EDITOR` where your terminal does.
- **Safe writes:** atomic, backed up first, and refused if the file would no longer parse.
- **Safe to re-run:** no duplicate lines; a changed `export` value updates its line in place.
- **No surprises:** it [refuses to edit code it could damage](https://github.com/ggthedev/envset/blob/main/docs/REFERENCE.md#lines-envset-wont-rewrite),
  won't replace your whole `PATH`, and rejects command substitution in values unless you pass `--raw`.
- **Undo:** `envset restore --target zshrc`, from the last ten backups.

## Install

macOS, Apple Silicon or Intel; each [release](https://github.com/ggthedev/envset/releases)
says the oldest macOS it runs on. Download the latest release, verify it and put it in `~/.local/bin`
(run this in zsh or bash):

```bash
(
  set -e
  arch=$(uname -m | sed 's/x86_64/amd64/')
  version=$(curl -fsSLo /dev/null -w '%{url_effective}' https://github.com/ggthedev/envset/releases/latest)
  version=${version##*/}
  file=envset_${version}_darwin_${arch}.tar.gz
  cd "$(mktemp -d)"
  curl -fsSLO "https://github.com/ggthedev/envset/releases/download/$version/$file"
  curl -fsSLO "https://github.com/ggthedev/envset/releases/download/$version/checksums.txt"
  shasum -a 256 --check --ignore-missing checksums.txt
  tar -xzf "$file" envset
  mkdir -p ~/.local/bin
  mv envset ~/.local/bin/
)
```

If `~/.local/bin` is not on your `PATH`, envset can add it. Run the line for
your shell, then open a new terminal:

```bash
~/.local/bin/envset add --type path_append --value '~/.local/bin' --target zshenv        # zsh
~/.local/bin/envset add --type path_append --value '~/.local/bin' --target bash_profile  # bash
~/.local/bin/envset add --type path_append --value '~/.local/bin' --target config_fish   # fish
```

bash reads only one login file. If you already use `~/.bash_login` or
`~/.profile`, envset says so and names the target to use instead.

If you downloaded with a browser and macOS blocks the file:
`xattr -d com.apple.quarantine <file>`.

With Go 1.26 or newer you can instead run
`go install github.com/ggthedev/envset@latest`, which installs to `~/go/bin`.

## Quick start

```bash
envset detect                                        # which shell / files envset sees
envset add --key JAVA_HOME --value /opt/jdk --yes    # auto-pick the file
envset add --key EDITOR --value nvim --target zshrc  # explicit file
envset add --type path_append --value /opt/homebrew/bin --target zshenv
envset add --type eval --value 'mise activate zsh' --target zshrc   # eval "$(mise activate zsh)"
envset list --target zshenv [--key JAVA_HOME]
envset remove --key EDITOR --target zshrc            # comments the line out
envset remove --key EDITOR --target zshrc --comment=false   # deletes it
envset remove --key PATH --value /opt/homebrew/bin --target zshenv
envset restore --target zshenv --list                # show backups
envset restore --target zshenv                       # undo the last change
envset audit                                         # health check, read-only
envset audit --dry-run                               # plus the diff of each automatic fix
envset audit --fix                                   # review findings, apply the fixes you accept
envset lazy pyenv --write                            # lazy-load a slow tool
envset version                                       # which build is this
eval "$(envset reload --target zshenv)"              # apply in the current shell
```

Run `envset add` or `envset remove` with no flags for an interactive wizard.

envset prints the lines it writes, removes, lists and reports on, **values
included**. Mind who can see your screen when a file holds secrets.

## Commands

| Command | Does |
|---|---|
| [`add`](https://github.com/ggthedev/envset/blob/main/docs/REFERENCE.md#add) | Add or update a variable, choosing the file if you don't |
| [`remove`](https://github.com/ggthedev/envset/blob/main/docs/REFERENCE.md#remove) | Comment out or delete it |
| [`restore`](https://github.com/ggthedev/envset/blob/main/docs/REFERENCE.md#restore) | Undo from a backup |
| [`audit`](https://github.com/ggthedev/envset/blob/main/docs/REFERENCE.md#audit) | Find problems in your startup files and fix some of them |
| [`lazy`](https://github.com/ggthedev/envset/blob/main/docs/REFERENCE.md#lazy) | Delay a slow tool's setup until first use |
| [`detect`, `list`, `reload`](https://github.com/ggthedev/envset/blob/main/docs/REFERENCE.md#detect-list-reload) | Inspect, and apply changes to the current shell |
| `version` | Show which build is running |

## Documentation

- [Reference](https://github.com/ggthedev/envset/blob/main/docs/REFERENCE.md): commands, value encoding, where entries go, environment variables
- [Logging](https://github.com/ggthedev/envset/blob/main/docs/LOGGING.md): what is recorded, and where
- [Development](https://github.com/ggthedev/envset/blob/main/docs/DEVELOPMENT.md): building, releases, project layout
- [Known limitations and TODO](https://github.com/ggthedev/envset/blob/main/docs/TODO.md)

## Reporting a problem

[Open an issue](https://github.com/ggthedev/envset/issues/new/choose). Include
`envset version`, `sw_vers -productVersion`, `uname -m`, your shell, the command,
what you expected, what happened, and the lines for that run from
`~/.config/envset/logs/envset.log` (`-v` adds detail). Issues are public: the log
is designed to leave out values, but it shows variable names and file paths, and
terminal output shows values. Check before you post, and don't attach your startup
files or backups.

To undo a change meanwhile: `envset restore --target <file>`.

## Limitations

Know these before using envset on files you care about:

- `remove --value` matches part of a value. Preview with `--dry-run`.
- `eval` and `source` lines can be added, but not updated or removed.
- Only `export NAME=…` and fish `set -x` are known by name; other forms are edited by hand.
- Ten backups per file are kept, and a file envset created has none. Keep your own copy.
- `--target launchd` keeps only one added `PATH` entry, and `restore` leaves the live session as it was.
- envset uses a small scanner, not a full shell parser. When unsure it refuses.

The [full list](https://github.com/ggthedev/envset/blob/main/docs/TODO.md#known-limitations)
says what to do instead.

## License

Copyright 2026 Gaurav Gupta. Licensed under the Apache License, Version 2.0: see
[LICENSE](LICENSE). You may use, change and share this code; keep the copyright
and [NOTICE](NOTICE) text, and mark the files you change.

The binaries also contain third-party code, whose licences are in
[THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt). After changing dependencies,
regenerate it with `scripts/third-party-notices.sh`.
