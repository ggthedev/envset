package targets

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ggthedev/envset/pkg/logger"
)

// This file holds the checks and rewrites that keep a well-formed request from
// producing a line, or a file, that breaks the shell.

var (
	// A command name or path, optionally under the home directory.
	commandWordRe = regexp.MustCompile(`^(?:\$HOME/|\$\{HOME\}/|~/)?[A-Za-z0-9_./+-]+$`)
	// $PATH or ${PATH…}, but not a longer name such as $PATHX.
	keepsPathRe = regexp.MustCompile(`\$PATH(?:[^A-Za-z0-9_]|$)|\$\{PATH[^A-Za-z0-9_]`)
)

// Words that make the value a statement of its own rather than a command whose
// output should be evaluated.
var shellStatements = []string{".", "alias", "cd", "eval", "export", "set", "source", "unset"}

// evalArgument returns what to write after "eval". A command typed bare, as
// $(command) or as "$(command)" becomes "$(command)": without the quotes the
// shell splits the command's output into words and its lines are lost.
// Anything else is returned as typed.
func evalArgument(value, shell string) string {
	defer logger.Enter()()
	v := strings.TrimSpace(value)
	if rest, ok := strings.CutPrefix(v, "eval "); ok {
		v = strings.TrimSpace(rest)
	}
	// fish also writes a command substitution as (command).
	if shell == "fish" && strings.HasPrefix(v, "(") && oneSubstitution("$"+v) {
		return `"$` + v + `"`
	}
	if oneSubstitution(v) {
		return `"` + v + `"`
	}
	fields := strings.Fields(v)
	if len(fields) > 0 && commandWordRe.MatchString(fields[0]) &&
		!slices.Contains(shellStatements, fields[0]) && !strings.ContainsAny(v, ";&|<>`") {
		return `"$(` + v + `)"`
	}
	return v
}

// oneSubstitution reports whether v is exactly one $(…), so that the closing
// parenthesis of the first "$(" is the last character.
func oneSubstitution(v string) bool {
	defer logger.Enter()()
	if !strings.HasPrefix(v, "$(") {
		return false
	}
	open := []byte{'('} // open parentheses and double quotes
	for i := 2; i < len(v); i++ {
		quoted := open[len(open)-1] == '"'
		switch c := v[i]; {
		case c == '\\':
			i++
		case c == '"' && quoted:
			open = open[:len(open)-1]
		case c == '"':
			open = append(open, '"')
		case c == '$' && quoted && i+1 < len(v) && v[i+1] == '(':
			open = append(open, '(')
			i++
		case quoted:
		case c == '\'':
			end := strings.IndexByte(v[i+1:], '\'')
			if end < 0 {
				return false
			}
			i += end + 1
		case c == '(':
			open = append(open, '(')
		case c == ')':
			if open = open[:len(open)-1]; len(open) == 0 {
				return i == len(v)-1
			}
		}
	}
	return false
}

// checkKeepsPath refuses to set PATH to a value that leaves the old PATH out:
// the shell would no longer find ordinary commands.
func checkKeepsPath(key, value string, quote QuoteMode) error {
	defer logger.Enter()()
	if key != "PATH" || quote == QuoteRaw || (quote != QuoteLiteral && keepsPathRe.MatchString(value)) {
		return nil
	}
	return fmt.Errorf("refusing to set PATH to a value that drops $PATH, because commands such as git would stop being found; " +
		"use --type path_append or --type path_prepend, or --raw if you really mean to replace it")
}

// bashLoginFiles is the order bash looks in at login. It reads only the first
// one that exists.
var bashLoginFiles = []string{".bash_profile", ".bash_login", ".profile"}

// checkNewBashLoginFile refuses to create a login file in the home folder that
// would take the place of one bash reads today.
func checkNewBashLoginFile(path, home string) error {
	defer logger.Enter()()
	at := slices.Index(bashLoginFiles, filepath.Base(path))
	dir, err := filepath.Abs(filepath.Dir(path))
	if at < 0 || err != nil || dir != filepath.Clean(home) {
		return nil
	}
	for i, name := range bashLoginFiles {
		other := filepath.Join(filepath.Dir(path), name)
		if _, err := os.Stat(other); err != nil || i == at {
			continue
		}
		if i < at {
			return nil // bash would not read the new file anyway
		}
		return fmt.Errorf("not creating %s: bash reads only the first of ~/.bash_profile, ~/.bash_login and ~/.profile at login, "+
			"so %s would stop being read; use --target %s, or create %s yourself and have it source %s",
			path, other, strings.TrimPrefix(name, "."), path, other)
	}
	return nil
}
