package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const acme = "# the toy app\nfind (?i)\\bacme\\b\nfind (^|/)ac(/|$)\nskip (?i)acme\\.example\n"

// checkout makes a repository with the files, committed on main.
func checkout(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	do(t, dir, "init", "-q", "-b", "main")
	write(t, dir, files)
	commit(t, dir, "Start")
	return dir
}

func do(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=T", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func commit(t *testing.T, dir, message string) {
	t.Helper()
	do(t, dir, "add", "-A")
	do(t, dir, "commit", "-q", "--allow-empty", "-m", message)
}

func names(t *testing.T, list, stdin string, args ...string) (int, string) {
	t.Helper()
	t.Setenv(variable, list)
	if _, ok := os.LookupEnv("GITHUB_EVENT_PATH"); ok && t.Name() != "TestPullRequest" {
		t.Setenv("GITHUB_EVENT_PATH", "")
	}
	var out bytes.Buffer
	code := run(args, strings.NewReader(stdin), &out, &out)
	return code, out.String()
}

func TestFindsEachPlace(t *testing.T) {
	dir := checkout(t, map[string]string{
		"README.md":     "A shop.\nMade for Acme.\n",
		"ac/main.go":    "package main\n",
		"go.sum":        "acme h1:x\n",
		"site.md":       "See acme.example for more.\n",
		"picture.bin":   "\x00 acme",
		"encoded.txt":   strings.Repeat("x", longest) + " acme\n",
		"untouched.txt": "acmeist poetry\n",
	})
	do(t, dir, "switch", "-q", "-c", "for-acme")
	commit(t, dir, "A field\n\nacme asked for it.")
	code, out := names(t, acme, "", "-base", "main", dir)
	if code != 1 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	for _, want := range []string{"README.md:2 ", `the path "ac/main.go"`, "the branch's name", "the message of commit "} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}
	if n := strings.Count(out, "::error::"); n != 4 {
		t.Errorf("%d places, want 4\n%s", n, out)
	}
	if strings.Contains(out, "Made for") || strings.Contains(out, "asked for it") {
		t.Errorf("the log repeats the text it found\n%s", out)
	}
}

func TestCleanPasses(t *testing.T) {
	dir := checkout(t, map[string]string{"README.md": "A shop.\n"})
	if code, out := names(t, acme, "", "-base", "main", dir); code != 0 || out != "" {
		t.Errorf("exit %d\n%s", code, out)
	}
}

func TestNoListSaysSo(t *testing.T) {
	dir := checkout(t, map[string]string{"README.md": "Acme\n"})
	if code, out := names(t, "", "", dir); code != 0 || !strings.Contains(out, "nobody looked") {
		t.Errorf("exit %d\n%s", code, out)
	}
}

func TestListFromAFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("HOME", home)
	t.Setenv("AppData", home)
	t.Setenv(variable, "")
	os.Unsetenv(variable)
	dir, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	write(t, dir, map[string]string{"neozp/private-names": acme})
	var out bytes.Buffer
	if code := run([]string{"-text"}, strings.NewReader("one\nfor acme\n"), &out, &out); code != 1 || !strings.Contains(out.String(), "line 2 of the text") {
		t.Errorf("exit %d\n%s", code, out.String())
	}
}

// A list that can't be read must not pass, and must not be repeated.
func TestBrokenList(t *testing.T) {
	for _, list := range []string{"find (acme", "acme", "find acme|", "skip acme", "look acme"} {
		code, out := names(t, list, "", "-text")
		if code != 2 || strings.Contains(out, "acme") {
			t.Errorf("%q: exit %d\n%s", list, code, out)
		}
	}
}

func TestCantLook(t *testing.T) {
	dir := checkout(t, map[string]string{"README.md": "A shop.\n"})
	for _, args := range [][]string{{t.TempDir()}, {"-base", "gone", dir}} {
		if code, out := names(t, acme, "", args...); code != 2 {
			t.Errorf("%v: exit %d\n%s", args, code, out)
		}
	}
}

func TestPullRequest(t *testing.T) {
	dir := checkout(t, map[string]string{"README.md": "A shop.\n"})
	event := filepath.Join(t.TempDir(), "event.json")
	t.Setenv("GITHUB_EVENT_PATH", event)
	for _, c := range []struct {
		event string
		want  []string
	}{
		{`{"ref":"refs/heads/main"}`, nil},
		{`{"pull_request":{"title":"A field","body":null,"head":{"ref":"field"}}}`, nil},
		{`{"pull_request":{"title":"For Acme","body":"one\ntwo, for acme","head":{"ref":"acme-field"}}}`,
			[]string{"request's title", "line 2 of the pull request's text", "request's branch"}},
	} {
		if err := os.WriteFile(event, []byte(c.event), 0o644); err != nil {
			t.Fatal(err)
		}
		code, out := names(t, acme, "", dir)
		if strings.Count(out, "::error::") != len(c.want) || (code == 1) != (len(c.want) > 0) {
			t.Errorf("%s: exit %d\n%s", c.event, code, out)
		}
		for _, w := range c.want {
			if !strings.Contains(out, w) {
				t.Errorf("no %q in\n%s", w, out)
			}
		}
	}
}
