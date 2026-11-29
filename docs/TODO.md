# Known limitations and TODO

What envset can't do yet, or gets wrong, as of 2026-11-29. To see the list for
the version you installed, open this file at that version's tag on GitHub.

## Known limitations

| # | What happens | What to do instead |
|---|---|---|
| [1](#1-remove---value-matches-part-of-a-line) | `remove --value` matches any part of a value: `bin` also matches `/opt/sbin`. A `PATH` line with several entries is removed whole. | Run with `--dry-run` first and give the full directory. Edit combined lines by hand. |
| [2](#2-eval-and-source-lines-can-only-be-added) | `eval` and `source` lines can be added but not updated or removed. A changed command adds a second line, and an older line without quotes stays. `--type source` asks for a `--key` it never writes. | Edit the file by hand, or run `envset restore` straight after the add. |
| [3](#3-only-export-and-set--x-are-known-by-name) | Only `export NAME=…` and fish `set -x` are known by name. For `NAME=value`, `export NAME`, `typeset -x`, `declare -x`, `set -gx` and `set -Ux`, `remove` finds nothing and `add` writes a second definition. `list` doesn't show `typeset -x` or `declare -x`. | Search the file and edit it by hand. |
| [4](#4-zsh-path-like-names) | In zsh, `--key path`, `fpath`, `cdpath`, `manpath` or `module_path` writes an `export` line that prints an error at every shell start. The value isn't changed. | For `PATH`, use `--type path_append`. Remove such a line with `envset remove --key <name>`. |
| [5](#5-backup-history-is-short) | Ten backups per file are kept from before changes, so after the eleventh change the original is gone. A file envset created has no backup. | Copy your startup files somewhere safe before you start. |
| [6](#6-secrets-are-recognised-by-name-only) | The secret warning goes by name: it misses `OPENAI_KEY`, `GH_PAT` and `DATABASE_URL`, and flags `GIT_AUTHOR_NAME`. Values are printed on screen whatever the name. | Don't rely on the warning. Mind who can see your screen. |
| [7](#7-envset_log_file-takes-over-the-file) | `ENVSET_LOG_FILE` pointed at an existing file changes its permissions to `0600` and writes log lines into it. | Point it at a new file used for nothing else. |
| [8](#8-a-target-path-is-treated-as-zsh) | A `--target` given as a path is checked and quoted as zsh (fish if it ends in `.fish`), whatever `--shell` says. | Use a target name such as `bashrc` where one exists, and check other files with `bash -n`. |
| [9](#9-launchd-environment-for-gui-apps) | `--target launchd`: only one added `PATH` entry is kept, and Dock apps may lose Homebrew from `PATH`. Removing `PATH` or running `restore` leaves the live session as it was (read from the code). `launchd.sh` holds values in plain text and is created with permissions `0755`. | Avoid `PATH` entries in `launchd`. After `restore`, use `launchctl unsetenv NAME`. |
| [10](#10-downloads-are-not-signed) | The downloads aren't signed with an Apple Developer ID or notarised, so macOS may block a copy downloaded with a browser. | Use the install commands in the README, or `xattr -d com.apple.quarantine <file>`. |
| — | envset reads shell files with a small scanner, not a full shell parser. It can't tell that an unconditional `return` or an unusual zsh short loop stops a line from running. | Check `envset list` if a change seems to have no effect. |
| — | Locking coordinates envset runs only. An editor saving at the same instant is narrowed by a re-check, not prevented. | Save and close the file before running envset. |
| — | `eval` lines for fish were tested with fish 4.7 only. | On an older fish, check the new line in a new terminal. |
| — | Not supported: `.env` files, IDE settings, Linux, Docker and Kubernetes. | |

## TODO

Items 1 to 10, with who is affected and what "done" means, so each can be picked
up on its own branch. Items 1 to 8 and 10 were left out of the safety fixes of
2026-11-29. When one is fixed, remove its row and its entry in the same change.

### 1. `remove --value` matches part of a line

- **Who's affected:** anyone removing one `PATH` entry.
- **Done when:** a value matches whole `PATH` entries only, and removing one entry of a combined line keeps the others.

### 2. `eval` and `source` lines can only be added

- **Who's affected:** anyone changing or undoing a tool's setup line.
- **Done when:** they can be listed, replaced and removed by naming the command or file, an unquoted `eval $(…)` is offered for repair, and `source` needs no `--key`.

### 3. Only `export` and `set -x` are known by name

- **Who's affected:** hand-written files and fish users.
- **Done when:** `add`, `remove` and `list` recognise the other forms, or say that the name is set in a form envset won't edit.

### 4. zsh path-like names

- **Who's affected:** zsh users passing one of these names to `--key`.
- **Done when:** envset refuses them and suggests the right way, as it does for `PATH`.

### 5. Backup history is short

- **Who's affected:** anyone who wants a file back as it was before envset.
- **Done when:** the first backup of each file is kept, and `restore` can undo the creation of a file.

### 6. Secrets are recognised by name only

- **Who's affected:** anyone keeping keys in startup files.
- **Done when:** `*_KEY`, `*_PAT` and URLs with passwords are recognised, `AUTHOR` names aren't, and listings hide those values unless asked.

### 7. `ENVSET_LOG_FILE` takes over the file

- **Who's affected:** anyone setting that variable.
- **Done when:** envset refuses a file that isn't already its log.

### 8. A target path is treated as zsh

- **Who's affected:** bash users with their own include files.
- **Done when:** the shell comes from `--shell` or the file name.

### 10. Downloads are not signed

- **Who's affected:** anyone downloading with a browser.
- **Done when:** release binaries are signed with a Developer ID and notarised.

Item 9, `launchd`, follows.

## 9. launchd: environment for GUI apps

Deferred from Phase 2, item 2E.

**Status:** deferred on 2026-11-27, so that Phase 2 can finish and merge without it.
**Branch when picked up:** a new branch from `develop`, e.g. `launchd-path`.
**Who's affected:** anyone using `--target launchd`, which sets variables for apps
launched from the Dock, Spotlight or Finder rather than from a terminal.
Shell-file targets (`.zshenv`, `.zshrc`, …) are unaffected.

### Problems (confirmed in `pkg/targets/launchd.go`)

1. **GUI apps lose Homebrew from PATH.** `launchd.sh` writes
   `launchctl setenv PATH "$PATH:<dir>"`. At login the script runs under launchd's
   minimal PATH (`/usr/bin:/bin:/usr/sbin:/sbin`), so `$PATH` expands to that,
   without `/opt/homebrew/bin` or `/usr/local/bin`.
2. **The live session and the next login disagree.** `applyImmediately` builds
   the value from the *terminal's* `$PATH` instead, so today's session gets
   one PATH and the next login gets another.
3. **A second PATH entry replaces the first.** `Add` matches existing lines by
   the prefix `launchctl setenv PATH `, so adding `/a` then `/b` leaves only `/b`.
4. **`export_and_path_append` drops its PATH half.** `Preview` falls through to
   the plain export case and writes only `launchctl setenv KEY value`.
5. **The plist is written but never registered.**
   `~/Library/LaunchAgents/com.envset.environment.plist` only takes effect at
   the next login. It is also built with `fmt.Sprintf`, so a script path
   containing `&` or `<` produces invalid XML.
6. **Changes aren't fully undone** (read from the code). Removing `PATH` doesn't
   unset it in the live session, and `restore` rewrites `launchd.sh` without
   touching the session or the launch agent.
7. **`launchd.sh` is created with mode `0755`** although it holds values.

### Plan

1. Manage PATH as one envset-owned block in `launchd.sh`, one line per entry:
   ```sh
   # >>> envset PATH >>>
   ENVSET_PATH="/usr/bin:/bin:/usr/sbin:/sbin"
   [ -d /opt/homebrew/bin ] && ENVSET_PATH="/opt/homebrew/bin:$ENVSET_PATH"
   [ -d /usr/local/bin ]    && ENVSET_PATH="/usr/local/bin:$ENVSET_PATH"
   ENVSET_PATH="$ENVSET_PATH:/my/append"
   ENVSET_PATH="/my/prepend:$ENVSET_PATH"
   launchctl setenv PATH "$ENVSET_PATH"
   # <<< envset PATH <<<
   ```
   - Adding an entry inserts one line, and removing one deletes only its line.
   - The same script works on Apple Silicon and Intel Macs.
   - Lines outside the block are left exactly as they are.
2. `applyImmediately` runs the script itself (`sh launchd.sh`), so the live
   session gets exactly what the next login will.
3. `export_and_path_append` writes the variable line plus a PATH-block entry,
   and removing the key removes both.
4. After creating the plist, run `launchctl bootstrap gui/$UID <plist>`. If
   that fails, say the change takes effect at the next login. XML-escape the
   script path.
5. Migrate existing `launchctl setenv PATH …` lines into the block on first
   write, and back up the file first as usual.

### Open question to settle first

Apple's documented way to set PATH for GUI apps is
`sudo launchctl config user path <value>`, which needs a reboot.
`launchctl setenv PATH` is known not to reach every app. Before building the
block, test on a real Mac whether an app launched from the Dock (e.g. VS Code
→ integrated terminal → `echo $PATH`) actually sees a `setenv PATH` value. If
it doesn't, the block should feed `launchctl config user path` instead
(needs sudo, opt-in), and envset should say so.

### Tests

- A golden file of `launchd.sh` after append, prepend, remove and re-add.
- `sh -n` passes on the generated script.
- The fake `runLaunchctl` receives `setenv PATH` with the computed value.
- The plist parses with `plutil -lint`, including for a script path containing `&`.

### Done when

On both an Apple Silicon and an Intel Mac, an app launched from the Dock sees
`/opt/homebrew/bin` (or `/usr/local/bin`) plus every entry you added, and
adding a second entry keeps the first.
