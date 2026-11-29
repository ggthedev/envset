package targets

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// However the command is typed, eval gets the quoted substitution. Anything
// that is not clearly one command is written as given.
func TestEvalValueForms(t *testing.T) {
	const want = `eval "$(mise activate zsh)"`
	for _, c := range []struct{ value, want string }{
		{`mise activate zsh`, want},
		{`$(mise activate zsh)`, want},
		{`"$(mise activate zsh)"`, want},
		{`eval "$(mise activate zsh)"`, want},
		{`eval mise activate zsh`, want},
		{`  mise activate zsh  `, want},
		{`$HOME/bin/tool init zsh`, `eval "$($HOME/bin/tool init zsh)"`},
		{`~/bin/tool init`, `eval "$(~/bin/tool init)"`},
		{`tool init --name "a b"`, `eval "$(tool init --name "a b")"`},
		{`$(printf ')')`, `eval "$(printf ')')"`},
		{`$(echo "$(date)")`, `eval "$(echo "$(date)")"`},
		// Not one command: left alone.
		{`$(a) $(b)`, `eval $(a) $(b)`},
		{`"$(a)" "$(b)"`, `eval "$(a)" "$(b)"`},
		{`"$MY_CMD"`, `eval "$MY_CMD"`},
		{`$MY_CMD`, `eval $MY_CMD`},
		{`tool init fish | source`, `eval tool init fish | source`},
		{`cd /tmp; ls`, `eval cd /tmp; ls`},
		{`export A=1`, `eval export A=1`},
		{`A=1`, `eval A=1`},
		{"`tool init`", "eval `tool init`"},
	} {
		st := &ShellTarget{shell: "zsh"}
		got, err := st.Preview("", c.value, VarTypeEval, QuoteExpand)
		if err != nil || got != c.want {
			t.Errorf("%q: got %q (err %v), want %q", c.value, got, err, c.want)
		}
	}
	// --raw keeps the text as typed.
	st := &ShellTarget{shell: "zsh"}
	if got, _ := st.Preview("", `mise activate zsh`, VarTypeEval, QuoteRaw); got != `eval mise activate zsh` {
		t.Errorf("raw: %q", got)
	}
}

// Setting PATH to something that drops $PATH is refused on every route.
func TestPathExportMustKeepPath(t *testing.T) {
	const secret = "/zzVALUEzz"
	home := t.TempDir()
	zsh, _ := NewShellTarget("zshrc", home)
	fish, _ := NewShellTarget("config_fish", home)
	launchd, _ := NewLaunchdTarget(home)

	for _, c := range []struct {
		name  string
		t     Target
		value string
		vt    VarType
		quote QuoteMode
		ok    bool
	}{
		{"plain", zsh, secret, VarTypeExport, QuoteExpand, false},
		{"similar name", zsh, "$PATHX:" + secret, VarTypeExport, QuoteExpand, false},
		{"literal", zsh, "$PATH:" + secret, VarTypeExport, QuoteLiteral, false},
		{"and append", zsh, secret, VarTypeExportAndPathAppend, QuoteExpand, false},
		{"fish_set", fish, secret, VarTypeFishSet, QuoteExpand, false},
		{"launchd", launchd, secret, VarTypeExport, QuoteExpand, false},
		{"keeps", zsh, secret + ":$PATH", VarTypeExport, QuoteExpand, true},
		{"braces", zsh, "${PATH}:" + secret, VarTypeExport, QuoteExpand, true},
		{"default form", zsh, "${PATH:-/bin}:" + secret, VarTypeExport, QuoteExpand, true},
		{"raw", zsh, secret, VarTypeExport, QuoteRaw, true},
	} {
		_, err := c.t.Add("PATH", c.value, c.vt, WriteOptions{DryRun: true, Quote: c.quote})
		if (err == nil) != c.ok {
			t.Errorf("%s: err = %v, want ok=%v", c.name, err, c.ok)
		}
		if err != nil && (!strings.Contains(err.Error(), "path_append") || strings.Contains(err.Error(), secret)) {
			t.Errorf("%s: error should suggest path_append and not quote the value: %v", c.name, err)
		}
	}
}

// bash reads only the first of .bash_profile, .bash_login and .profile, so
// creating an earlier one would silently disable the file in use.
func TestNoNewBashLoginFileHidesAnother(t *testing.T) {
	for _, c := range []struct {
		have    []string
		target  string
		suggest string // "" means the write is allowed
	}{
		{nil, "bash_profile", ""},
		{nil, "bash_login", ""},
		{[]string{".profile"}, "bash_profile", "--target profile"},
		{[]string{".profile"}, "bash_login", "--target profile"},
		{[]string{".bash_login"}, "bash_profile", "--target bash_login"},
		{[]string{".bash_login", ".profile"}, "bash_profile", "--target bash_login"},
		{[]string{".profile"}, "path:.bash_profile", "--target profile"},
		{[]string{".bash_profile"}, "bash_login", ""}, // never read anyway
		{[]string{".bash_profile"}, "profile", ""},
		{[]string{".profile", ".bash_profile"}, "bash_profile", ""}, // it exists
		// bash does not read login files from any other folder.
		{[]string{"dotfiles/.profile"}, "path:dotfiles/.bash_profile", ""},
	} {
		home := t.TempDir()
		os.MkdirAll(filepath.Join(home, "dotfiles"), 0o755)
		for _, f := range c.have {
			os.WriteFile(filepath.Join(home, f), []byte("export OLD=1\n"), 0o644)
		}
		name := c.target
		if rest, ok := strings.CutPrefix(name, "path:"); ok {
			name = filepath.Join(home, rest)
		}
		target, err := Factory(name, home)
		if err != nil {
			t.Fatal(err)
		}
		for _, dry := range []bool{true, false} {
			_, err = target.Add("NEW", "1", VarTypeExport, WriteOptions{DryRun: dry})
			if c.suggest == "" {
				if err != nil {
					t.Errorf("have %v, add to %s: %v", c.have, c.target, err)
				}
				continue
			}
			if err == nil || !strings.Contains(err.Error(), c.suggest) {
				t.Errorf("have %v, add to %s (dry=%v): err = %v, want a refusal naming %q", c.have, c.target, dry, err, c.suggest)
			}
			if _, statErr := os.Stat(target.Path()); statErr == nil {
				t.Errorf("have %v: %s was created", c.have, c.target)
			}
		}
	}
}
