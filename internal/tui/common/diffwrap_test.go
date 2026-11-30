package common

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/MiguelFPP/tui-editor/internal/domain"
)

// The marks sit at both ends of the long line, so the wrapped rows can be checked for its first and
// its last part.
const (
	wrapHeadMark = "CABEZA"
	wrapTailMark = "COLA"
)

// longSource builds a source line about width cells wide, with one mark at each end.
func longSource(width int) string {
	return wrapHeadMark + strings.Repeat("x", max(width-len(wrapHeadMark)-len(wrapTailMark), 0)) + wrapTailMark
}

// wrapDiff is one hunk with a single changed pair: the tests replace its text with the content of
// the sides they pass.
func wrapDiff() domain.Diff {
	return domain.Diff{
		Path: "main.go",
		Hunks: []domain.DiffHunk{{
			Header:   "@@ -1,1 +1,1 @@",
			OldStart: 1, OldLines: 1, NewStart: 1, NewLines: 1,
			Lines: []domain.DiffLine{
				{Kind: domain.Removed, Text: "vieja", OldLine: 1},
				{Kind: domain.Added, Text: "nueva", NewLine: 1},
			},
		}},
	}
}

// TestRenderDiffSplitLayoutWrapsALongExactLine wraps the whole-file text instead of clipping it.
func TestRenderDiffSplitLayoutWrapsALongExactLine(t *testing.T) {
	const width = 60
	text := longSource(110)

	layout := RenderDiffSplitLayout(wrapDiff(), width, true, DiffSides{Old: text + "\n", New: text + "\n"})
	rows := strings.Split(layout.Body, "\n")

	if len(rows) < 3 {
		t.Fatalf("rows = %d, want the title and several wrapped rows", len(rows))
	}
	for index, row := range rows {
		if got := lipgloss.Width(row); got > width+len([]rune(splitSeparator)) {
			t.Errorf("row %d = %d cells, want at most %d", index, got, width+len([]rune(splitSeparator)))
		}
	}

	body := plainANSI(layout.Body)
	for _, want := range []string{wrapHeadMark, wrapTailMark} {
		if !strings.Contains(body, want) {
			t.Errorf("body = %q, want %q", body, want)
		}
	}

	// The continuation rows never repeat the number nor the marker of the first one.
	bodyRows := strings.Join(rows[1:], "\n")
	if got := strings.Count(plainANSI(bodyRows), "-"); got != 1 {
		t.Errorf("removed markers = %d, want one on the first row", got)
	}
	if got := strings.Count(plainANSI(bodyRows), "+"); got != 1 {
		t.Errorf("added markers = %d, want one on the first row", got)
	}
}

// TestRenderDiffSplitLayoutWrapsAContextLineOnBothSides keeps both columns on the same rows.
func TestRenderDiffSplitLayoutWrapsAContextLineOnBothSides(t *testing.T) {
	const width = 60

	d := domain.Diff{
		Path: "main.go",
		Hunks: []domain.DiffHunk{{
			Header:   "@@ -1,1 +1,1 @@",
			OldStart: 1, OldLines: 1, NewStart: 1, NewLines: 1,
			Lines: []domain.DiffLine{{Kind: domain.Context, Text: longSource(110), OldLine: 1, NewLine: 1}},
		}},
	}

	rows := strings.Split(RenderDiffSplitLayout(d, width, false, DiffSides{}).Body, "\n")
	if len(rows) < 3 {
		t.Fatalf("rows = %d, want the title and several wrapped rows", len(rows))
	}

	for index, row := range rows[1:] {
		left, right, ok := strings.Cut(row, splitSeparator)
		if !ok {
			t.Fatalf("row %d = %q, want both columns", index, row)
		}
		if left != right {
			t.Errorf("row %d left = %q, right = %q, want the same wrapped text", index, left, right)
		}
	}
}

// TestRenderDiffSplitLayoutWrapsALongRemovedLineAlone leaves the empty side blank on every
// continuation row.
func TestRenderDiffSplitLayoutWrapsALongRemovedLineAlone(t *testing.T) {
	const width = 60
	text := longSource(110)

	d := domain.Diff{
		Path: "main.go",
		Hunks: []domain.DiffHunk{{
			Header:   "@@ -1,1 +0,0 @@",
			OldStart: 1, OldLines: 1, NewStart: 0, NewLines: 0,
			Lines: []domain.DiffLine{{Kind: domain.Removed, Text: text, OldLine: 1}},
		}},
	}

	layout := RenderDiffSplitLayout(d, width, true, DiffSides{Old: text + "\n"})
	rows := strings.Split(layout.Body, "\n")
	if len(rows) < 3 {
		t.Fatalf("rows = %d, want the title and several wrapped rows", len(rows))
	}

	for index, row := range rows[1:] {
		_, right, ok := strings.Cut(plainANSI(row), splitSeparator)
		if !ok {
			t.Fatalf("row %d = %q, want both columns", index, row)
		}
		if strings.TrimSpace(right) != "" {
			t.Errorf("row %d right = %q, want it blank for the empty side", index, right)
		}
	}

	if got := strings.Count(plainANSI(strings.Join(rows[1:], "\n")), "-"); got != 1 {
		t.Errorf("removed markers = %d, want one on the first row", got)
	}
	if !strings.Contains(plainANSI(layout.Body), wrapTailMark) {
		t.Errorf("body = %q, want the tail of the removed line", plainANSI(layout.Body))
	}
}

// TestRenderDiffSplitLayoutCountsTheWrappedRows reports the display rows of every hunk and keeps
// the whole text of the fallback, which is no longer clipped.
func TestRenderDiffSplitLayoutCountsTheWrappedRows(t *testing.T) {
	const width = 60

	d := wrapDiff()
	text := longSource(110)
	d.Hunks[0].Lines[0].Text = text
	d.Hunks[0].Lines[1].Text = text

	layout := RenderDiffSplitLayout(d, width, false, DiffSides{})

	if len(layout.HunkRows) != 1 {
		t.Fatalf("HunkRows = %v, want one hunk", layout.HunkRows)
	}
	if layout.HunkRows[0] <= 2 {
		t.Errorf("HunkRows[0] = %d, want the title plus several wrapped rows", layout.HunkRows[0])
	}
	if got := len(strings.Split(layout.Body, "\n")); got != layout.HunkRows[0] {
		t.Errorf("body rows = %d, want %d", got, layout.HunkRows[0])
	}
	if !strings.Contains(layout.Body, wrapTailMark) {
		t.Errorf("body = %q, want the tail of the fallback text", layout.Body)
	}
}

// TestRenderDiffSplitLayoutDoesNotRepeatTheNoNewlineMarker wraps the short marker without drawing
// it again on its continuation row.
func TestRenderDiffSplitLayoutDoesNotRepeatTheNoNewlineMarker(t *testing.T) {
	d := domain.Diff{
		Path: "main.go",
		Hunks: []domain.DiffHunk{{
			Header:   "@@ -1,1 +0,0 @@",
			OldStart: 1, OldLines: 1, NewStart: 0, NewLines: 0,
			Lines: []domain.DiffLine{
				{Kind: domain.Removed, Text: "vieja", OldLine: 1},
				{Kind: domain.NoNewline},
			},
		}},
	}

	body := RenderDiffSplitLayout(d, 60, false, DiffSides{}).Body
	if got := strings.Count(body, `\ No newline`); got != 1 {
		t.Errorf("marker seen %d times, want it once across its rows", got)
	}
}

// TestRenderDiffSplitLayoutHasNoRowsForNotices keeps binary and empty diffs on the unified render.
func TestRenderDiffSplitLayoutHasNoRowsForNotices(t *testing.T) {
	for name, d := range map[string]domain.Diff{
		"binario": {Binary: true},
		"vacío":   {},
	} {
		layout := RenderDiffSplitLayout(d, 60, false, DiffSides{})
		if layout.HunkRows != nil {
			t.Errorf("%s: HunkRows = %v, want nil", name, layout.HunkRows)
		}
		if layout.Body != RenderDiff(d, 60, false) {
			t.Errorf("%s: Body = %q, want the unified notice", name, layout.Body)
		}
	}
}
