package cmd_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The command typed for eval, in any of its forms, must define in a new shell
// what the tool's multi-line output defines. Unquoted, it is a parse error.
func TestEvalOfAMultiLineToolWorksInRealShells(t *testing.T) {
	for _, c := range []struct {
		shell, target, script, probe string
		flags                        []string
	}{
		{"zsh", "zshrc", "if true; then\n  envset_probe() {\n    echo activated\n  }\nfi\n", "envset_probe", []string{"-i"}},
		{"bash", "bashrc", "if true; then\n  envset_probe() {\n    echo activated\n  }\nfi\n", "envset_probe", []string{"-i"}},
		{"fish", "config_fish", "if true\n  function envset_probe\n    echo activated\n  end\nend\n", "envset_probe", nil},
	} {
		// Named, because a subtest name becomes part of its temp directory.
		forms := map[string]string{"bare": "faketool activate", "substitution": "$(faketool activate)", "quoted": `"$(faketool activate)"`}
		if c.shell == "fish" {
			forms["fish-parentheses"] = "(faketool activate)"
		}
		for name, form := range forms {
			t.Run(c.shell+"/"+name, func(t *testing.T) {
				shell := lookShell(t, c.shell)
				home := t.TempDir()
				bin := filepath.Join(home, "bin")
				os.MkdirAll(bin, 0o755)
				tool := "#!/bin/sh\ncat <<'END'\n" + c.script + "END\n"
				if err := os.WriteFile(filepath.Join(bin, "faketool"), []byte(tool), 0o755); err != nil {
					t.Fatal(err)
				}
				for _, args := range [][]string{
					{"add", "--type", "path_prepend", "--value", bin},
					{"add", "--type", "eval", "--value", form}, // no --key
				} {
					args = append([]string{"--shell", c.shell}, append(args, "--target", c.target)...)
					if r := run(t, home, args...); r.code != 0 {
						t.Fatalf("envset %v: exit %d: %s", args, r.code, r.stderr)
					}
				}
				got := startShell(t, shell, home, c.probe, c.flags...)
				if !strings.Contains(got, "activated") {
					t.Errorf("after --value %q the new shell printed %q", form, got)
				}
			})
		}
	}
}

func TestEvalNeedsNoKeyAndPicksAFile(t *testing.T) {
	home := t.TempDir()
	// Other keyless lines must not count as "already defined".
	os.WriteFile(filepath.Join(home, ".zshenv"), []byte("export A=1\neval \"$(old env)\"\n"), 0o644)
	r := run(t, home, "--shell", "zsh", "add", "--type", "eval", "--value", "mise activate zsh", "--yes")
	if r.code != 0 || !strings.Contains(r.stdout, `eval "$(mise activate zsh)"`) ||
		strings.Contains(r.stdout, "already") || strings.Contains(r.stderr, "WARNING") {
		t.Fatalf("code=%d stdout=%q stderr=%q", r.code, r.stdout, r.stderr)
	}
	if b, _ := os.ReadFile(filepath.Join(home, ".zshrc")); string(b) != "eval \"$(mise activate zsh)\"\n" {
		t.Fatalf(".zshrc = %q", b)
	}
}

func TestPATHRefusalLeavesTheFileAlone(t *testing.T) {
	home := t.TempDir()
	rc := filepath.Join(home, ".zshenv")
	os.WriteFile(rc, []byte("export A=1\n"), 0o644)
	for _, extra := range [][]string{{"--target", "zshenv"}, {"--yes"}} {
		r := run(t, home, append([]string{"--shell", "zsh", "add", "--key", "PATH", "--value", "/x"}, extra...)...)
		if r.code == 0 || !strings.Contains(r.stderr, "path_append") {
			t.Errorf("%v: code=%d stderr=%q", extra, r.code, r.stderr)
		}
	}
	if b, _ := os.ReadFile(rc); string(b) != "export A=1\n" {
		t.Fatalf(".zshenv = %q", b)
	}
}

// With only ~/.bash_login, auto-placement may not create a file that hides it.
func TestAutoPlacementDoesNotHideBashLogin(t *testing.T) {
	home := t.TempDir()
	os.WriteFile(filepath.Join(home, ".bash_login"), []byte("export OLD=1\n"), 0o644)
	r := run(t, home, "--shell", "bash", "add", "--key", "JAVA_HOME", "--value", "/opt/jdk", "--yes")
	if r.code == 0 || !strings.Contains(r.stderr, "--target bash_login") {
		t.Fatalf("code=%d stdout=%q stderr=%q", r.code, r.stdout, r.stderr)
	}
	if _, err := os.Stat(filepath.Join(home, ".bash_profile")); err == nil {
		t.Fatal(".bash_profile was created")
	}
}

func TestRepeatedRestoreSaysNothingChanged(t *testing.T) {
	home := t.TempDir()
	for _, v := range []string{"1", "2"} {
		if r := run(t, home, "add", "--key", "FOO", "--value", v, "--target", "zshrc"); r.code != 0 {
			t.Fatal(r.stderr)
		}
	}
	if r := run(t, home, "restore", "--target", "zshrc"); r.code != 0 || !strings.Contains(r.stdout, "Restored") {
		t.Fatalf("first restore: %d %q %q", r.code, r.stdout, r.stderr)
	}
	for _, extra := range [][]string{{"--dry-run"}, nil} {
		r := run(t, home, append([]string{"restore", "--target", "zshrc"}, extra...)...)
		if r.code != 0 || !strings.Contains(r.stdout, "No change") || !strings.Contains(r.stdout, "--list") {
			t.Errorf("repeat %v: %d %q %q", extra, r.code, r.stdout, r.stderr)
		}
	}
}
