# envset reference

Every command and how envset decides what to write. For a guided start see the
[tutorial](TUTORIAL.md).

It works with `.zshenv`, `.zshrc`, `.zprofile`, `.bashrc`, `.bash_profile`,
`.profile`, `config.fish` and macOS `launchd`.

## What envset guarantees

- **It picks the right file.** `PATH` and `JAVA_HOME` go in `.zshenv` so scripts
  and cron see them; `EDITOR` and aliases go in `.zshrc`. It also follows your
  `source` chains and warns when a file never gets loaded.
- **It protects your config.**
  - Writes are atomic: a temp file is written first, then swapped in.
  - Every change to an existing file is preceded by a backup (the last ten are kept).
  - Parallel runs wait for each other, and a file that changed while envset was editing it is left alone.
  - A file you made read-only (`chmod a-w`) is refused.
  - envset refuses any change that would stop the file parsing (checked with `zsh -n`, `bash -n` or `fish --no-execute`).
  - Symlinks into a dotfiles repo stay symlinks, and file permissions are kept.
- **It's safe to re-run.**
  - Adding an identical line does nothing.
  - Adding the same `export` or `set -x` key with a new value updates that line in place, keeping its trailing comment.
  - Removing a line leaves the rest of the file byte-for-byte identical.
  - It [won't rewrite code it could damage](#lines-envset-wont-rewrite), such as a definition inside an `if`.
- **It keeps your shell working.**
  - Setting `PATH` to a value without `$PATH` is [refused](#path).
  - It won't create a [bash login file](#bash-login-files) that would stop bash reading yours.
- **It blocks injection.**
  - Variable names are validated.
  - Command substitution (`$(...)` or backticks) in a value is rejected unless you explicitly pass `--raw`.
- **Undo is one command:** `envset restore --target zshrc`.

What envset can't do yet is listed under [known limitations](TODO.md#known-limitations).

## Which shell?

envset edits the files of your shell: the nearest zsh, bash or fish in the
process tree, skipping `sh`, so scripts, cron and IDE tasks still target your
real shell. If none is found, it uses `$SHELL`, then your macOS account's login
shell, then zsh. Override it with `--shell zsh|bash|fish` or
`ENVSET_SHELL`. `~/.gg_system_exports` and `~/.gg_system_interactive` are used
only on Macs where they exist.

## Interactive wizard

Run `envset add` or `envset remove` with no flags to start an interactive wizard.
Give some flags and the wizard asks only for the rest.
Prompts go to stderr, so stdout stays clean for `eval`. Without a terminal
(cron, pipes, `< /dev/null`) or with `--yes`, a missing flag is an error
instead of a prompt, so envset never hangs in a script.

## Commands

### `add`

| Flag | Meaning |
|---|---|
| `-k, --key` | Variable name (`[A-Za-z_][A-Za-z0-9_]*`). Not needed for `eval` and `path_*` types |
| `--value` | Value (see [Value encoding](#value-encoding)) |
| `-t, --target` | File: `zshenv`, `zshrc`, `zprofile`, `bashrc`, `bash_profile`, `profile`, `bash_login`, `config_fish`, `gg_system_exports`, `gg_system_interactive`, `launchd`, or a path such as `~/.my_exports` |
| `--type` | `export` (default), `export_and_path_append`, `path_append`, `path_prepend`, `eval`, `source`, `fish_set` |
| `--yes` | Accept the auto-placed file when `--target` is omitted (required for non-interactive auto-placement) |
| `--literal` / `--raw` | Change value encoding |
| `--dry-run` | Show exactly what would change; write nothing |
| `--append` | Never edit existing lines: add a new one at the end that overrides them |
| `--print-source` | Print only `source <file>` on stdout, so `eval "$(envset add … --print-source)"` applies it immediately |

What `add` does depends on what's already in the file:

| Already in the file | Result |
|---|---|
| Nothing for this key | The line is appended |
| An identical line | `No change` (nothing is written) |
| The key with a different value | That line is updated in place, and envset shows the old and new versions |

For PATH types, envset only checks whether the exact entry is already there. It never replaces your existing PATH lines.

If the same key is also set in another file, envset tells you which value your
shells will actually use (it follows load order and `source` lines). When you
don't pass `--target`, it suggests the definition that wins, so the change takes
effect. Commented-out lines don't count as definitions.

#### `eval` lines

Give the command whose output the shell should run:

```bash
envset add --type eval --value 'mise activate zsh' --target zshrc
# writes: eval "$(mise activate zsh)"
```

`$(mise activate zsh)` and `"$(mise activate zsh)"` are written the same way.
The quotes matter: without them the shell splits the command's output into words,
and a script of several lines stops working.

Anything that is not clearly one command (for example one with `|`, `;` or `&&`,
or several substitutions) is written as given, so check the line envset shows.
`--raw` always writes your text as typed. An `eval` line has no variable name, so
`--key` is ignored.

#### PATH

Use `--type path_append` or `path_prepend`. An `export` of `PATH` (or
`--target launchd`) is refused unless the value includes `$PATH`, because
replacing the whole `PATH` stops the shell finding commands such as `git`.
`--raw` writes it anyway.

#### bash login files

At login bash reads only the first of `~/.bash_profile`, `~/.bash_login` and
`~/.profile`. envset won't create `.bash_profile` or `.bash_login` if that would
stop bash reading the file you have now; it names the target to use instead.

### Lines envset won't rewrite

envset edits a definition only when it is one whole statement that always runs.
Otherwise it changes nothing, shows the lines (secrets hidden) and says why:

```console
$ envset add --key EDITOR --value vim --target zshenv
  line 5: export EDITOR='nano'
  line 7: export EDITOR='zed'
Error: not changing EDITOR in ~/.zshenv: it is set inside a block (if, case, loop or function) (line 5, 7); edit it by hand, or pass --append to add a new line at the end that overrides it
```

This covers definitions:
- inside `if`, `case`, a loop, a function, `{ }` or `( )`;
- sharing a line with other code (`export A=1; export B=2`, or two assignments);
- continued from or onto another line (a trailing `\`, `&&`, `||` or `|`).

Text inside heredocs and multi-line strings is ignored. `add --append` writes a
new line instead; `remove` has no override, so edit those lines by hand.

### `remove`

Comments the matching line(s) out by default (`# export FOO=…`). Pass
`--comment=false` to delete them instead.

- **PATH:** removing it requires `--value <dir>`, so one entry can be removed without wiping the others. A bare `remove --key PATH` is refused.
- **`export_and_path_append` keys:** removing the key also removes its `export PATH="$PATH:$KEY"` companion line.
- **Already-commented lines:** commenting them again does nothing.

### `restore`

envset keeps backups of each file in
`~/.config/envset/backups/` (mode 0600): the last 10 taken before a change, and
the last 10 saved before a restore. Each backup is named after the file
and a timestamp, e.g. `home__.zshrc.20261126T230923.088904000`.

```bash
envset restore --target zshrc --list           # newest first
envset restore --target zshrc                  # restore the most recent backup
envset restore --target zshrc --backup <file>  # restore a specific one
envset restore --target zshrc --dry-run
```

Before restoring, envset saves the current contents as a backup marked
*pre-restore*. A plain `envset restore` skips that copy, so to undo a restore,
pick the pre-restore backup with `--backup`.

A plain restore always means the newest backup taken before a change. Running it
again therefore does not step further back: envset says the file already matches
and changes nothing. For an older copy, use `--list` and `--backup`.

### `audit`

`envset audit` scans every known config file and reports:
- PATH assignments that corrupt `$PATH`
- a quoted `~` in `PATH` (`"~/bin:$PATH"`), which zsh and scripts never expand
- exports placed in interactive-only files
- `source` chains that never load a file
- duplicate `compinit` calls
- slow tool inits (pyenv, nvm, …)
- keys defined in more than one file

It exits non-zero if it finds errors.

Two findings have an automatic fix, which comments a line out: a corrupted `PATH`
assignment, and an extra `compinit` call. A line is fixed only if it is a complete
statement outside any block; otherwise it is reported for you to fix. A key
defined in several files is only reported, because which definition is in use
depends on load order and conditions.

`--dry-run` adds a diff of each fix
without prompting or writing. `--fix` walks through the findings one by one and
needs a terminal; `--fix --yes` applies every fix without asking. If a file
changed since the audit ran, nothing is written. Every fixed file is backed up first.

`audit` and `audit --dry-run` never write anything. `~/.config/envset/ideals.json`
and `custom.json` (the findings you chose to acknowledge during `--fix`) are
written only by `--fix`.
- A malformed `custom.json` gives a warning, and the audit runs without it; the file is never overwritten.
- Rule paths are stored as `~/…`, so you can sync `~/.config/envset` between Macs.
  `--fix` only forgets a rule when its file is missing under this Mac's home.

### `lazy`

Prints, or with `--write` appends once, a wrapper function that delays a slow
tool's `init` until you first run it:

```bash
envset lazy pyenv          # print
envset lazy pyenv --write  # add to your interactive rc file (no duplicates)
envset lazy mytool --init-cmd "mytool init zsh"
```

Tool names may contain letters, digits and `_ . + -`.
`starship`, `oh-my-posh`, `direnv`, `atuin` and `mcfly` are refused: their init
installs a prompt or hook, which a lazy wrapper would leave missing.

### `detect`, `list`, `reload`

- `detect` shows the shell envset places entries for and how it chose it, the shell it is running under, and which of that shell's config files exist.
- `list --target X [--key K]` shows the definitions in a file (exports, assignments, `source`, `eval`, aliases), including commented-out ones.
- `reload [--target X]` prints `source` lines for `eval`. Without `--target`, it prints the files your shell reads at startup, in load order (for zsh: `.zshenv`, `.zprofile`, `.zshrc`). A child process can't change its parent shell's environment, so this is how you apply a change to the shell you're in:

```bash
eval "$(envset reload --target zshenv)"
# or put this alias in ~/.zshrc:
alias eset='function _eset(){ eval "$(envset add "$@" --print-source)"; }; _eset'
```

## Value encoding

| Mode | Example input | Written as | Notes |
|---|---|---|---|
| default | `/opt/jdk` | `export K=/opt/jdk` | Simple values stay unquoted |
| default | `$HOME/bin` | `export K="$HOME/bin"` | `$VAR` and `${VAR}` expand |
| default | `~/bin` | `export K="$HOME/bin"` | A leading `~/` becomes `$HOME/` so it still expands |
| default | `say "hi"` | `export K="say \"hi\""` | `"` and `\` are escaped |
| default | `$(brew --prefix)` | **rejected** | It would run on every shell start |
| `--literal` | `$HOME $(x)` | `export K='$HOME $(x)'` | Nothing expands |
| `--raw` | `$(brew --prefix)` | `export K=$(brew --prefix)` | Unchecked; you own the syntax |

Values that zsh would expand (starting `=`, or containing `:=`) are quoted, and
fish files use fish's own quoting.

Values must be a single line. For `--type eval`, the value is a command, not
text to quote; see [`eval` lines](#eval-lines).

## Where things go

When `--target` is omitted, envset works out what the variable is for, its intent,
and picks the file whose *effective* scope covers it:

| Intent | Example | zsh | bash |
|---|---|---|---|
| Every shell, including scripts and cron | `PATH`, `JAVA_HOME`, `GOPATH` | `.zshenv` | `.bash_profile` / `.profile` |
| Login shells | `SSH_AUTH_SOCK` | `.zprofile` | `.bash_profile` |
| Interactive only | `EDITOR`, `PS1`, aliases | `.zshrc` | `.bashrc` |
| GUI apps (Dock, Spotlight) | anything needed by IDEs | `launchd` | `launchd` |

If your shell has no file for a scope (bash has none that every shell reads;
fish has only `config.fish`), envset uses the closest one and says so.

A file's *effective* scope is the broadest scope that actually loads it. For example,
if `~/.gg_system_exports` is declared for all sessions but only `.zprofile`
sources it, its effective scope is *login*. The placer then picks a better file
and warns you. `envset audit` explains how to fix the chain.

### launchd (GUI apps)

`--target launchd` writes `launchctl setenv` lines to
`~/.config/envset/launchd.sh` and installs
`~/Library/LaunchAgents/com.envset.environment.plist`, which runs the script at
login. It also applies the change to the current login session right away.

## Environment variables

| Variable | Effect |
|---|---|
| `ENVSET_LOG_FILE`, `ENVSET_LOG_DIR` | Log location |
| `ENVSET_SHELL` | Shell to place entries for (`zsh`, `bash`, `fish`); same as `--shell` |
| `ENVSET_BACKUP_DIR` | Backup location (default `~/.config/envset/backups`) |
| `ENVSET_NO_SYNTAX_CHECK=1` | Skip the shell parse check before writing. Not recommended |
| `XDG_CONFIG_HOME` | Base for the config directory |
