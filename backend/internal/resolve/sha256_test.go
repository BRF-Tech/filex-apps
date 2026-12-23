package resolve

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brf-tech/filex-apps/backend/internal/domain"
)

// A real repository of git's SHA-256 object format, read by git itself behind
// the addresses GitHub answers: a lightweight and an annotated tag go through
// every check of the resolver, and what is recorded is git's own 64-digit
// commit id.
func TestResolve_ARealSHA256Repository(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git on this machine")
	}
	dir := t.TempDir()
	git := func(args ...string) (string, error) {
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "core.autocrlf=false", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false",
			"-c", "user.name=alice", "-c", "user.email=alice@example.com"}, args...)...)
		// Nothing of the machine's own git: not its configuration, nor the
		// GIT_DIR a hook runs the tests with.
		for _, kv := range os.Environ() {
			if !strings.HasPrefix(kv, "GIT_") {
				cmd.Env = append(cmd.Env, kv)
			}
		}
		cmd.Env = append(cmd.Env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
		out, err := cmd.Output()
		return string(out), err
	}
	if _, err := git("init", "-q", "--object-format=sha256"); err != nil {
		t.Skipf("this git has no SHA-256 object format: %v", err)
	}
	for name, body := range map[string]string{
		"filex-app.json":   `{"manifest_version":1,"name":"lang-xx","version":"1.0.0","label":{"en":"Example"},"ui_locales":{"xx":{"a":"b"}}}`,
		".filex-apps.json": `{"publisher":"alice","summary":{"en":"An example pack."},"description":"STORE.md"}`,
		"STORE.md":         "# Example\n",
		"LICENSE":          "MIT\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"add", "."}, {"commit", "-q", "-m", "first"}, {"tag", "v1.0.0"}, {"tag", "-a", "v1.0.0-annotated", "-m", "annotated"}} {
		if _, err := git(args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	head, err := git("rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	head = strings.TrimSpace(head)
	if len(head) != 64 {
		t.Fatalf("git made the commit %q, not a SHA-256 one", head)
	}

	f := newFake(t)
	f.srv.Config.Handler = gitHubOf("alice/lang-xx", git)
	for _, tag := range []string{"v1.0.0", "v1.0.0-annotated"} {
		res, checks, err := f.resolver(t, nil, Limits{}).Resolve(context.Background(), domain.ResolveRequest{Repo: "alice/lang-xx", Ref: tag, Publisher: "alice"})
		if err != nil || statuses(checks) != "repo_access=passed tag=passed manifest=passed consent=passed artifacts=skipped media=skipped" {
			t.Errorf("%s: %v %s: %s", tag, err, statuses(checks), last(checks).Message)
			continue
		}
		if res.CommitSHA != head || res.Name != "lang-xx" || res.License != "MIT" || res.Description != "# Example\n" ||
			!strings.HasSuffix(res.ManifestURL, "/alice/lang-xx/"+head+"/filex-app.json") {
			t.Errorf("%s: %+v", tag, res)
		}
	}
}

// gitHubOf answers the GitHub reads of one repository (its record, a tag, a
// tag object, the license at a commit, a raw file) from a git repository.
func gitHubOf(full string, git func(...string) (string, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		show := func(args ...string) string {
			out, err := git(args...)
			if err != nil {
				return ""
			}
			return strings.TrimSpace(out)
		}
		body := ""
		if api, ok := strings.CutPrefix(r.URL.Path, "/repos/"+full); !ok {
			at, path, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"+full+"/"), "/")
			body, _ = git("cat-file", "blob", at+":"+path)
		} else if tag, ok := strings.CutPrefix(api, "/git/ref/tags/"); ok {
			if id := show("rev-parse", "--verify", "refs/tags/"+tag); id != "" {
				body = `{"ref":"refs/tags/` + tag + `","object":{"sha":"` + id + `","type":"` + show("cat-file", "-t", id) + `"}}`
			}
		} else if id, ok := strings.CutPrefix(api, "/git/tags/"); ok {
			if show("cat-file", "-t", id) == "tag" {
				body = `{"sha":"` + id + `","object":{"sha":"` + show("rev-parse", id+"^{commit}") + `","type":"commit"},"verification":{"verified":false,"reason":"unsigned"}}`
			}
		} else if api == "/license" {
			if blob := show("rev-parse", "--verify", r.URL.Query().Get("ref")+":LICENSE"); blob != "" {
				body = `{"path":"LICENSE","sha":"` + blob + `","license":{"spdx_id":"MIT"}}`
			}
		} else if api == "" {
			body = `{"id":11,"name":"lang-xx","full_name":"` + full + `","visibility":"public","owner":{"id":12,"login":"alice","type":"User"}}`
		}
		if body == "" {
			w.WriteHeader(http.StatusNotFound)
			body = `{"message":"Not Found","status":"404"}`
		}
		_, _ = w.Write([]byte(body))
	})
}
