package internal_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// shippedDocs returns the paths under docs/ that the release workflow's zip
// step copies into the zip, as written in the workflow.
func shippedDocs(workflow string) []string {
	_, step, found := strings.Cut(workflow, "- name: zip")
	if !found {
		return nil
	}
	step, _, _ = strings.Cut(step, "- name:")
	var out []string
	for _, line := range strings.Split(step, "\n") {
		words := strings.Fields(line)
		if len(words) == 0 || words[0] != "cp" {
			continue
		}
		// The last word is where the copy goes.
		for _, w := range words[1 : len(words)-1] {
			if w == "docs" || strings.HasPrefix(w, "docs/") {
				out = append(out, strings.TrimSuffix(w, "/"))
			}
		}
	}
	return out
}

// docLinks returns the paths under docs/ a Markdown page links to.
func docLinks(page string) []string {
	var out []string
	for _, m := range regexp.MustCompile(`(?:\]\(|src=")(docs/[^)#"]+)`).FindAllStringSubmatch(page, -1) {
		out = append(out, m[1])
	}
	return out
}

// files lists every file under the shipped paths, a folder standing for all
// it holds, as slash paths from root.
func files(t *testing.T, root string, shipped []string) []string {
	t.Helper()
	var out []string
	for _, s := range shipped {
		err := filepath.WalkDir(filepath.Join(root, filepath.FromSlash(s)), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, err := filepath.Rel(root, path)
			out = append(out, filepath.ToSlash(rel))
			return err
		})
		if err != nil {
			t.Errorf("the zip step of release.yml copies %s: %v", s, err)
		}
	}
	return out
}

// compare returns the links that are not shipped files (unshipped) and the
// shipped files nothing links to (unread).
func compare(shipped, links []string) (unshipped, unread []string) {
	for _, l := range links {
		if !slices.Contains(shipped, l) {
			unshipped = append(unshipped, l)
		}
	}
	for _, s := range shipped {
		if !slices.Contains(links, s) {
			unread = append(unread, s)
		}
	}
	return unshipped, unread
}

func read(t *testing.T, parts ...string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(append([]string{repoRoot(t)}, parts...)...))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The zip is for a person running Runwatch: it carries README.md and the
// pages and pictures README.md links to. docs/ also holds the working
// records (agreements, runbook, work log, debt register); those stay out.
func TestTheReleaseZipCarriesTheDocsTheReadmeLinksToAndNoOthers(t *testing.T) {
	shipped := files(t, repoRoot(t), shippedDocs(read(t, ".github", "workflows", "release.yml")))
	links := docLinks(read(t, "README.md"))
	if len(shipped) == 0 || len(links) == 0 {
		t.Fatalf("found %d files copied by the zip step and %d links in README.md", len(shipped), len(links))
	}
	unshipped, unread := compare(shipped, links)
	for _, l := range unshipped {
		t.Errorf("README.md links to %s, which the zip step of release.yml does not copy", l)
	}
	for _, s := range unread {
		t.Errorf("the zip step of release.yml copies %s, which README.md does not link to", s)
	}
}

func TestTheZipCheckCatchesBothMistakes(t *testing.T) {
	root := t.TempDir()
	for _, f := range []string{"docs/CONFIGURATION.md", "docs/runbook.md", "docs/img/flyout.png", "docs/work-log/2026-12-01.md"} {
		path := filepath.Join(root, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	links := docLinks(`[a](docs/CONFIGURATION.md#keys) <img src="docs/img/flyout.png" width="3"> [c](PLAN.md)`)
	if !slices.Equal(links, []string{"docs/CONFIGURATION.md", "docs/img/flyout.png"}) {
		t.Fatalf("links read: %v", links)
	}

	whole := shippedDocs(`steps:
  - name: zip
    run: |
      cp README.md dist/
      cp -r docs dist/docs
  - name: attach
    run: cp docs/TESTING.md dist/
`)
	if !slices.Equal(whole, []string{"docs"}) {
		t.Fatalf("paths read from a step that copies the whole folder: %v", whole)
	}
	unshipped, unread := compare(files(t, root, whole), links)
	slices.Sort(unread)
	if len(unshipped) != 0 || !slices.Equal(unread, []string{"docs/runbook.md", "docs/work-log/2026-12-01.md"}) {
		t.Errorf("the whole folder: unshipped %v, unread %v", unshipped, unread)
	}

	unshipped, unread = compare(files(t, root, []string{"docs/img", "docs/runbook.md"}), links)
	if !slices.Equal(unshipped, []string{"docs/CONFIGURATION.md"}) || !slices.Equal(unread, []string{"docs/runbook.md"}) {
		t.Errorf("a page missing and a record added: unshipped %v, unread %v", unshipped, unread)
	}
}
