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
		"go.sum":        "shop.example/toys v1.0.0 h1:MJHVTG+ac/2ohLX5NKN9q/ac/rIDkyVhg6UtoHlQBAc=\n",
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
	for _, want := range []string{"README.md:2 ", `the path "***/main.go"`, "the branch's name", "the message of commit "} {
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

// A name at the end of a line is found whatever ends the line: GitHub's page sends
// a pull request's text with \r\n, and $ doesn't match before a \r.
func TestALineOfWindows(t *testing.T) {
	if code, out := names(t, acme, "one\r\nfor example.com/ac\r\n", "-text"); code != 1 || !strings.Contains(out, "line 2 of") {
		t.Errorf("a text: exit %d\n%s", code, out)
	}
	dir := checkout(t, map[string]string{"go.mod": "require (\r\n\texample.com/ac\r\n)\r\n"})
	if code, out := names(t, acme, "", dir); code != 1 || !strings.Contains(out, "go.mod:2 ") {
		t.Errorf("a file: exit %d\n%s", code, out)
	}
}

// What a commit of the branch added is public after a push, although a later one
// takes it out again.
func TestACommitThatALaterOneTakesBack(t *testing.T) {
	dir := checkout(t, map[string]string{"README.md": "A shop.\nBuilt for Acme.\n", "old.md": "acme\n"})
	do(t, dir, "switch", "-q", "-c", "field")
	write(t, dir, map[string]string{"README.md": "A small shop.\nBuilt for Acme.\nWith fields.\n"}) // the name isn't its own
	commit(t, dir, "Words")
	write(t, dir, map[string]string{"docs/a b.md": "one\nas acme does\n", "ac/x.md": "x\n"})
	commit(t, dir, "A field")
	do(t, dir, "rm", "-q", "-r", "docs", "ac", "old.md")
	write(t, dir, map[string]string{"README.md": "A small shop.\n"})
	commit(t, dir, "Clean up")

	code, out := names(t, acme, "", "-base", "main", dir)
	if n := strings.Count(out, "::error::"); code != 1 || n != 2 || !strings.Contains(out, `adds in "docs/a b.md"`) || !strings.Contains(out, `the path "***/x.md"`) {
		t.Errorf("exit %d, %d places\n%s", code, n, out)
	}
	if strings.Contains(out, "as acme does") {
		t.Errorf("the log repeats the text it found\n%s", out)
	}
	if code, out := names(t, acme, "", dir); code != 0 {
		t.Errorf("without -base: exit %d\n%s", code, out)
	}
}

// Another repository inside this one has no file here to read, and its path is
// public all the same.
func TestACommitThatAddsAnotherRepository(t *testing.T) {
	dir := checkout(t, map[string]string{"README.md": "A shop.\n"})
	do(t, dir, "switch", "-q", "-c", "field")
	const other = "160000,1111111111111111111111111111111111111111,"
	do(t, dir, "update-index", "--add", "--cacheinfo", other+"libs/ac", "--cacheinfo", other+"libs/toys")
	do(t, dir, "commit", "-q", "-m", "Two libraries")
	do(t, dir, "update-index", "--cacheinfo", "160000,2222222222222222222222222222222222222222,libs/ac")
	do(t, dir, "commit", "-q", "-m", "A newer one")
	do(t, dir, "rm", "-q", "--cached", "libs/ac", "libs/toys")
	do(t, dir, "commit", "-q", "-m", "Without them")

	code, out := names(t, acme, "", "-base", "main", dir)
	if n := strings.Count(out, "::error::"); code != 1 || n != 1 || !strings.Contains(out, `the path "libs/***" of commit`) {
		t.Errorf("exit %d, %d places\n%s", code, n, out)
	}
}

// A merge brings what is public already, and is asked for what it adds itself.
func TestAMerge(t *testing.T) {
	dir := checkout(t, map[string]string{"a.md": "a\n"})
	do(t, dir, "switch", "-q", "-c", "field")
	write(t, dir, map[string]string{"b.md": "b\n"})
	commit(t, dir, "A field")
	do(t, dir, "switch", "-q", "main")
	write(t, dir, map[string]string{"c.md": "old acme\n"})
	commit(t, dir, "Another")
	do(t, dir, "switch", "-q", "field")
	do(t, dir, "merge", "-q", "--no-commit", "main")
	write(t, dir, map[string]string{"c.md": "old\n", "b.md": "b for acme\n"})
	commit(t, dir, "Merge main")
	write(t, dir, map[string]string{"b.md": "b\n"})
	commit(t, dir, "Clean up")
	code, out := names(t, acme, "", "-base", "main", dir)
	if n := strings.Count(out, "::error::"); code != 1 || n != 1 || !strings.Contains(out, `adds in "b.md"`) {
		t.Errorf("exit %d, %d places\n%s", code, n, out)
	}
}

func TestFindsWhatIsNotAddedYet(t *testing.T) {
	dir := checkout(t, map[string]string{".gitignore": "*.log\n"})
	write(t, dir, map[string]string{"new.md": "acme\n", "run.log": "acme\n"})
	if code, out := names(t, acme, "", dir); code != 1 || strings.Count(out, "::error::") != 1 || !strings.Contains(out, "new.md:1 ") {
		t.Errorf("exit %d\n%s", code, out)
	}
}

func TestReadsOtherEncodingsAndLocks(t *testing.T) {
	dir := checkout(t, map[string]string{
		"windows.txt":       "\xff\xfea\x00c\x00m\x00e\x00",
		"go.sum":            "example.com/ac v1.0.0 h1:" + strings.Repeat("ab/c/ac/", 5) + "xyz=\n",
		"package-lock.json": "\"integrity\": \"sha512-" + strings.Repeat("ab/c/ac/", 10) + "xyzxyz==\",\n\"resolved\": \"https://acme/x.tgz\"\n",
	})
	list := strings.Replace(acme, "find (^|/)ac(/|$)", "find   (^|/)ac(/|$| )  ", 1) // as a form pastes it
	code, out := names(t, list, "", dir)
	for _, want := range []string{"windows.txt:1 ", "go.sum:1 ", "package-lock.json:2 "} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}
	if n := strings.Count(out, "::error::"); code != 1 || n != 3 {
		t.Errorf("exit %d, %d places\n%s", code, n, out)
	}
}

// Only a whole hash is one: what begins as a hash does is read.
func TestReadsWhatLooksLikeAHash(t *testing.T) {
	dir := checkout(t, map[string]string{"cache/sha256-deadbeef/acme/main.go": "x\n", "a.md": "h1:acme\nhttps://registry.example/sha256-abc123/acme/pkg\n"})
	code, out := names(t, acme, "", dir)
	if n := strings.Count(out, "::error::"); code != 1 || n != 3 {
		t.Errorf("exit %d, %d places, want 3\n%s", code, n, out)
	}
	if code, out := names(t, acme, "Built on sha256-acme.\n", "-text"); code != 1 {
		t.Errorf("a text: exit %d\n%s", code, out)
	}
	if code, out := names(t, acme, "\xff\xfea\x00c\x00m\x00e\x00", "-text"); code != 1 {
		t.Errorf("a text in UTF-16: exit %d\n%s", code, out)
	}
}

// What git shows of a file has nothing to do with what a push makes public.
func TestACommitWhoseFileGitTakesForData(t *testing.T) {
	dir := checkout(t, map[string]string{".gitattributes": "*.svg -diff\n*.lock binary\n", "old.svg": "as acme does\n"})
	do(t, dir, "switch", "-q", "-c", "field")
	write(t, dir, map[string]string{
		"windows.txt": "\xff\xfea\x00c\x00m\x00e\x00",
		"wide.txt":    "\xff\xfe\x00\x00a\x00\x00\x00c\x00\x00\x00m\x00\x00\x00e\x00\x00\x00",
		"a.svg":       "<acme/>\n",
		"b.lock":      "acme\n",
		"old.svg":     "new\nas acme does\n", // was there
		"data.bin":    "\x00\x01 acme ",
	})
	if err := os.Symlink("../acme/x", filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	commit(t, dir, "A field")
	code, out := names(t, acme, "", "-base", "HEAD", dir)
	if n := strings.Count(out, "::error::"); code != 1 || n != 6 {
		t.Errorf("the files: exit %d, %d places, want 6\n%s", code, n, out)
	}
	do(t, dir, "rm", "-q", "windows.txt", "wide.txt", "a.svg", "b.lock", "link", "old.svg")
	commit(t, dir, "Clean up")
	code, out = names(t, acme, "", "-base", "main", dir)
	for _, want := range []string{"windows.txt", "wide.txt", "a.svg", "b.lock", "link"} {
		if !strings.Contains(out, "adds in \""+want+"\"") {
			t.Errorf("nothing on %s", want)
		}
	}
	if n := strings.Count(out, "::error::"); code != 1 || n != 5 {
		t.Errorf("exit %d, %d places, want 5\n%s", code, n, out)
	}
}

// A path is its commit's own only where the commit adds it.
func TestACommitThatChangesAFileOfAnOldPath(t *testing.T) {
	dir := checkout(t, map[string]string{"ac/x.md": "x\n", "README.md": "A shop.\n"})
	do(t, dir, "switch", "-q", "-c", "field")
	write(t, dir, map[string]string{"ac/x.md": "y\n"})
	commit(t, dir, "Words")
	do(t, dir, "rm", "-q", "-r", "ac")
	commit(t, dir, "Clean up")
	if code, out := names(t, acme, "", "-base", "main", dir); code != 0 {
		t.Errorf("exit %d\n%s", code, out)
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
	for _, args := range [][]string{{t.TempDir()}, {"-base", "gone", dir}, {"-base", "main", "-text"}} {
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

// A short name turns up in data by chance, and so a long line isn't looked at for
// one, nor what a skip takes out. A whole name doesn't.
func TestAWholeNameInData(t *testing.T) {
	list := "always (?i)acme\nfind \\bac\\b\nskip [a-z_]{60,}\n"
	long := strings.Repeat("x", longest)
	for text, want := range map[string]int{
		"a " + strings.Repeat("test_", 12) + "acme_orders b\n": 1,
		`{"a":"` + long + `","b":"Acme"}` + "\n":               1,
		long + " ac\n":                                         0,
		"for ac\n":                                             1,
		"h1:acme" + strings.Repeat("a", 39) + "=\n":            0,
	} {
		if code, out := names(t, list, text, "-text"); code != want {
			t.Errorf("%.80q: exit %d, want %d\n%s", text, code, want, out)
		}
	}
	if code, out := names(t, "always (?i)acme\n", "Acme\n", "-text"); code != 1 {
		t.Errorf("a list with nothing else: exit %d\n%s", code, out)
	}
}

// Who made a commit is as public as what it says.
func TestWhoMadeACommit(t *testing.T) {
	dir := checkout(t, map[string]string{"README.md": "A shop.\n"})
	do(t, dir, "switch", "-q", "-c", "field")
	do(t, dir, "commit", "-q", "--allow-empty", "--author", "A <a@acme.test>", "-m", "One")
	do(t, dir, "-c", "user.name=Acme", "commit", "-q", "--allow-empty", "--author", "A <a@b.test>", "-m", "Two")
	commit(t, dir, "Three")
	code, out := names(t, acme, "", "-base", "main", dir)
	if n := strings.Count(out, "::error::"); code != 1 || n != 2 || !strings.Contains(out, "who made commit ") || strings.Contains(out, "a@acme") {
		t.Errorf("exit %d, %d places\n%s", code, n, out)
	}
}

// A log is public and stays when a branch is taken back, so a path is shown
// without the name in it.
func TestAPathIsShownWithoutTheName(t *testing.T) {
	dir := checkout(t, map[string]string{"README.md": "A shop.\n"})
	do(t, dir, "switch", "-q", "-c", "field")
	write(t, dir, map[string]string{"examples/Acme-shop/main.go": "package acme\n", "libs/ac/ac/x.md": "x\n", "acme/acme_test.go": "x\n", "big/shop.md": "x\n"})
	commit(t, dir, "A field")
	code, out := names(t, "always (?i)acme\nfind (^|/)ac(/|$)\nfind big/shop\n", "", "-base", "main", dir)
	if code != 1 || strings.Contains(strings.ToLower(out), "acme") || strings.Contains(out, "/ac/") || strings.Contains(out, "shop.md") {
		t.Errorf("exit %d\n%s", code, out)
	}
	for _, want := range []string{`the path "examples/***/main.go"`, `the path "libs/***/***/x.md"`, `the path "***/***"`, `the path "***" `, "examples/***/main.go:1 ", `adds in "examples/***/main.go"`} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}
}

// What a skip takes out leaves a gap, or its two sides would make a name.
func TestASkipLeavesAGap(t *testing.T) {
	if code, out := names(t, "find acme\nskip shop\n", "acshopme\n", "-text"); code != 0 {
		t.Errorf("exit %d\n%s", code, out)
	}
}

// ~/.config is looked in on every system, also where programs keep their
// settings elsewhere.
func TestListFromTheHomeFolder(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "elsewhere"))
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("AppData", filepath.Join(home, "elsewhere"))
	t.Setenv(variable, "")
	os.Unsetenv(variable)
	write(t, home, map[string]string{".config/neozp/private-names": acme})
	var out bytes.Buffer
	if code := run([]string{"-text"}, strings.NewReader("for acme\n"), &out, &out); code != 1 {
		t.Errorf("exit %d\n%s", code, out.String())
	}
}
