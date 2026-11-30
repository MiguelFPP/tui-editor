package gitpanel

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/MiguelFPP/tui-editor/internal/domain"
	"github.com/MiguelFPP/tui-editor/internal/testutil/fakes"
)

// wrapTailMark ends the long line of the fixture, so a wrapped row can be checked for its last part.
const wrapTailMark = "COLA"

// wrapFake answers a diff whose first hunk carries a line wider than the preview column.
func wrapFake(t *testing.T) *fakes.GitService {
	t.Helper()

	git := gitFake(t)
	git.OnDiff = func(_ context.Context, req domain.DiffRequest) (domain.Diff, error) {
		return domain.Diff{
			Path: req.Path, Staged: req.Staged,
			Hunks: []domain.DiffHunk{
				{
					Header:   "@@ -1,1 +1,1 @@",
					OldStart: 1, OldLines: 1, NewStart: 1, NewLines: 1,
					Lines: []domain.DiffLine{
						{Kind: domain.Removed, Text: "uno", OldLine: 1},
						{Kind: domain.Added, Text: strings.Repeat("largo ", 30) + wrapTailMark, NewLine: 1},
					},
				},
				changeAt(20, "veinte", "VEINTE"),
			},
		}, nil
	}

	return git
}

// wrappedSplit opens the panel on the long line, in the aligned layout.
func wrappedSplit(t *testing.T) Model {
	t.Helper()

	m := open(t, wrapFake(t))
	m.SetSize(160, 24)
	m = press(t, m, key(tea.KeyDown))
	m = press(t, m, key(tea.KeyEnter))

	return goTo(t, m, Diff)
}

// TestWrappedRowsFollowTheAlignedSpans keeps the spans of a wrapped hunk on its display rows, so the
// cursor and the click still land on the hunk that was drawn.
func TestWrappedRowsFollowTheAlignedSpans(t *testing.T) {
	m := wrappedSplit(t)
	if !m.splitDiffWanted() {
		t.Skipf("preview width %d is below the threshold", m.previewWidth())
	}
	if len(m.hunkRows) != 2 {
		t.Fatalf("hunkRows = %d, want 2", len(m.hunkRows))
	}

	rows := m.hunkRows[0].end - m.hunkRows[0].start
	if rows <= 3 {
		t.Fatalf("first hunk takes %d rows, want the wrapped line to grow it", rows)
	}

	// The body grows past one row per aligned pair.
	if want := len(domain.AlignDiff(m.diff)) + len(m.diff.Hunks); len(m.diffLines) <= want {
		t.Errorf("diffLines = %d, want more than the %d unwrapped rows", len(m.diffLines), want)
	}

	for index, span := range m.hunkRows {
		title := plain(m.diffLines[span.start-1])
		if !strings.HasPrefix(title, "@@") {
			t.Errorf("row %d = %q, want the title of hunk %d", span.start, title, index)
		}
	}
	if m.hunkRows[1].start != m.hunkRows[0].end {
		t.Errorf("second hunk starts at %d, want %d", m.hunkRows[1].start, m.hunkRows[0].end)
	}
	if last := m.hunkRows[len(m.hunkRows)-1].end - 1; last != len(m.diffLines) {
		t.Errorf("spans reach row %d of %d rendered lines", last, len(m.diffLines))
	}

	// Every rendered row fits the preview and the long line keeps its tail.
	for index, line := range m.diffLines {
		if got := lipgloss.Width(line); got > m.previewWidth() {
			t.Errorf("row %d = %d cells, want at most %d", index, got, m.previewWidth())
		}
	}
	if body := plain(strings.Join(m.diffLines, "\n")); !strings.Contains(body, wrapTailMark) {
		t.Errorf("rows = %q, want the tail of the long line", body)
	}

	// The click on the second title moves the hunk cursor to its hunk.
	next := clickAt(t, m, m.previewRect.Min.X+1, m.previewRect.Min.Y+m.hunkRows[1].start)
	if got := next.hunkCursor; got != 1 {
		t.Errorf("hunkCursor = %d, want 1", got)
	}
}
