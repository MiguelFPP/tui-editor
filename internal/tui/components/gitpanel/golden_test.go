package gitpanel

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/MiguelFPP/tui-editor/internal/domain"
)

// updateGold rewrites the golden files: make test-run PKG='./internal/tui/components/gitpanel/...' RUN=TestGolden -update.
var updateGold = flag.Bool("update", false, "reescribe los golden files de testdata")

// The goldens fix the panel size so they never depend on the terminal of the environment.
const (
	goldenWidth = 80
	// goldenSplitWidth leaves the preview the cells the split diff needs.
	goldenSplitWidth = 120
	goldenHeight     = 16
)

// checkGolden compares the visible text of one view against its golden file.
func checkGolden(t *testing.T, name, got string) {
	t.Helper()

	got = trimTrailingCells(got)
	path := filepath.Join("testdata", name)
	if *updateGold {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatalf("creando testdata: %v", err)
		}
		if err := os.WriteFile(path, []byte(got+"\n"), 0o644); err != nil {
			t.Fatalf("escribiendo %s: %v", path, err)
		}

		return
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("leyendo %s: %v", path, err)
	}

	if want := strings.TrimSuffix(string(data), "\n"); got != want {
		t.Errorf("%s:\n got %q\nwant %q", name, got, want)
	}
}

// trimTrailingCells keeps the golden files free of padding whitespace.
func trimTrailingCells(view string) string {
	lines := strings.Split(view, "\n")
	for index, line := range lines {
		lines[index] = strings.TrimRight(line, " ")
	}

	return strings.Join(lines, "\n")
}

func TestGoldenCommitModal(t *testing.T) {
	m := open(t, gitFake(t))
	m.SetSize(goldenWidth, goldenHeight)

	m = editKey(t, m, key('c'))
	m = typeText(t, m, "arregla el panel de git")

	checkGolden(t, "commit_modal.golden", plain(m.View()))
}

func TestGoldenBranchPrompt(t *testing.T) {
	m := goTo(t, open(t, gitFake(t)), Branches)
	m.SetSize(goldenWidth, goldenHeight)

	m = settle(t, m, typed('n'))
	m = typeText(t, m, "feature-ui")

	checkGolden(t, "branch_prompt.golden", plain(m.View()))
}

func TestGoldenDeleteConfirmation(t *testing.T) {
	m := goTo(t, open(t, gitFake(t)), Branches)
	m.SetSize(goldenWidth, goldenHeight)

	m = settle(t, m, key(tea.KeyDown))
	m = settle(t, m, typed('x'))

	checkGolden(t, "confirm_delete.golden", plain(m.View()))
}

func TestGoldenConflictBanner(t *testing.T) {
	m := open(t, gitFake(t))
	m.SetSize(goldenWidth, goldenHeight)

	checkGolden(t, "conflict_banner.golden", plain(m.View()))
}

// TestGoldenApproxNotice pins the preview of a diff with one side missing.
func TestGoldenApproxNotice(t *testing.T) {
	git, files := panelWithSides(t, hunkDiff("uno", "dos", "DOS"), "uno\ndos\n", "uno\nDOS\n")
	git.OnFileAt = func(context.Context, domain.FileRev, domain.RelPath) (domain.RevisionContent, error) {
		return domain.RevisionContent{}, fmt.Errorf("git: FileAt: %w", domain.ErrNotFound)
	}

	m := openWithFiles(t, git, files)
	m.SetSize(goldenSplitWidth, goldenHeight) // the preview only exists in the split layout
	m = selectPath(t, m, "main.go")

	checkGolden(t, "approx_notice.golden", plain(m.View()))
}

func TestGoldenStableAcrossRenders(t *testing.T) {
	m := open(t, gitFake(t))
	m.SetSize(goldenWidth, goldenHeight)

	first := plain(m.View())
	for range 3 {
		if again := plain(m.View()); again != first {
			t.Fatalf("View() = %q, want the stable %q", again, first)
		}
	}
}
