package app

import (
	"context"
	"image"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/MiguelFPP/tui-editor/internal/domain"
	"github.com/MiguelFPP/tui-editor/internal/testutil/fakes"
	"github.com/MiguelFPP/tui-editor/internal/tui/styles"
)

// canvasSizes are the terminal sizes every layout has to survive.
var canvasSizes = []struct {
	name          string
	width, height int
}{
	{name: "minimum", width: minWidth, height: minHeight},
	{name: "default", width: defaultWidth, height: defaultHeight},
	{name: "wide", width: 120, height: 40},
}

// twoContainersDocker turns the Docker fake into a list of two named containers.
func twoContainersDocker(t *testing.T, deps Deps) {
	t.Helper()

	docker := deps.Docker.(*fakes.DockerService)
	docker.OnContainers = func(context.Context, domain.ContainerScope) ([]domain.ContainerSummary, error) {
		return []domain.ContainerSummary{
			{ID: "aaaaaaaaaaaaaaaa", Name: "web", Image: "nginx:latest", State: domain.ContainerRunning},
			{ID: "bbbbbbbbbbbbbbbb", Name: "db", Image: "postgres:16", State: domain.ContainerExited},
		}, nil
	}
}

// dockerTitle returns the plain text of the first row of the Docker panel.
func dockerTitle(m Model) string {
	rows := strings.Split(m.View().Content, "\n")
	if m.dockerRect.Min.Y < 0 || m.dockerRect.Min.Y >= len(rows) {
		return ""
	}

	return plainCells(rows[m.dockerRect.Min.Y])
}

// outerRect is kept for the tests that still describe a panel as an outer box; the
// base panels no longer draw a frame, so the panel rectangle is already the outer one.
func outerRect(inner image.Rectangle) image.Rectangle {
	return inner
}

// frameEscape is the ANSI prefix the token of a style emits.
func frameEscape(t *testing.T, style lipgloss.Style) string {
	t.Helper()

	rendered := style.Render("x")
	end := strings.IndexByte(rendered, 'm')
	if end < 0 {
		t.Fatalf("token rendered %q, want an ANSI escape", rendered)
	}

	return rendered[:end+1]
}

// cellRange returns the rendered cells between two columns of a row, escapes included.
func cellRange(row string, from, to int) string {
	var b strings.Builder

	visible := 0
	inEscape := false

	for _, r := range row {
		switch {
		case r == 0x1b:
			inEscape = true
			if visible >= from && visible < to {
				b.WriteRune(r)
			}
		case inEscape:
			if visible >= from && visible < to {
				b.WriteRune(r)
			}
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}
		default:
			if visible >= from && visible < to {
				b.WriteRune(r)
			}
			visible++
		}
	}

	return b.String()
}

// rowCells returns the plain cells of one rendered row.
func rowCells(t *testing.T, content string, y int) []rune {
	t.Helper()

	rows := strings.Split(content, "\n")
	if y < 0 || y >= len(rows) {
		t.Fatalf("row %d is outside the %d rendered rows", y, len(rows))
	}

	return []rune(plainCells(rows[y]))
}

// assertGlyph fails when the cell x of a row is not want.
func assertGlyph(t *testing.T, row []rune, x int, want rune) {
	t.Helper()

	if x < 0 || x >= len(row) {
		t.Fatalf("column %d is outside the %d rendered cells", x, len(row))
	}
	if row[x] != want {
		t.Errorf("cell %d = %q, want %q", x, row[x], want)
	}
}

// assertFrame reports whether the cell at column x carries the escape.
func assertFrame(t *testing.T, row string, x int, escape string, want bool) {
	t.Helper()

	cell := cellRange(row, x, x+1)
	if got := strings.Contains(cell, escape); got != want {
		t.Errorf("cell at column %d = %q, want the escape %q present %v", x, cell, escape, want)
	}
}

func TestPanelsFillTheCanvasWithoutFrames(t *testing.T) {
	for _, size := range canvasSizes {
		for _, tab := range []Tab{FilesTab, GitTab, DockerTab} {
			t.Run(size.name+"/"+tab.String(), func(t *testing.T) {
				m := newSized(t, testDeps(t), size.width, size.height)
				m, _ = press(t, m, tabKey(tab))

				content := m.View().Content
				rows := strings.Split(content, "\n")
				if len(rows) != size.height {
					t.Fatalf("rendered %d rows, want %d", len(rows), size.height)
				}

				for i, row := range rows {
					width := lipgloss.Width(row)
					if width > size.width {
						t.Errorf("row %d = %d cells, want at most %d", i, width, size.width)
					}
					if i >= headerRows && width != size.width {
						t.Errorf("row %d = %d cells, want the full width %d", i, width, size.width)
					}
					if strings.ContainsRune(plainCells(row), '╭') {
						t.Errorf("row %d = %q, want no rounded frame", i, plainCells(row))
					}
				}

				body := bodyHeight(size.height)
				if m.tab == FilesTab {
					treeW := m.treeRect.Dx()
					if treeW == 0 {
						t.Fatal("tree width = 0, want the split")
					}
					for y := headerRows; y < headerRows+body; y++ {
						row := rowCells(t, content, y)
						assertGlyph(t, row, treeW, '│')
					}
				}
			})
		}
	}
}

func TestFocusedDividerUsesTheAccent(t *testing.T) {
	accent := frameEscape(t, styles.DividerFocus)
	muted := frameEscape(t, styles.Divider)
	if accent == muted {
		t.Fatalf("divider tokens render the same escape %q, want two distinct tokens", accent)
	}

	m := newSized(t, testDeps(t), 120, 40)
	if m.Focus() != FocusTree {
		t.Fatalf("Focus() = %v, want the tree", m.Focus())
	}

	rows := strings.Split(m.View().Content, "\n")
	divider := m.treeRect.Dx()
	assertFrame(t, rows[headerRows], divider, accent, true)
	assertFrame(t, rows[headerRows], divider, muted, false)

	m = openFile(t, m, "main.go")
	if m.Focus() != FocusEditor {
		t.Fatalf("Focus() = %v, want the editor", m.Focus())
	}

	rows = strings.Split(m.View().Content, "\n")
	assertFrame(t, rows[headerRows], divider, accent, false)
	assertFrame(t, rows[headerRows], divider, muted, true)
}

func TestClicksOnTheFirstBodyRowSelectTheFirstItem(t *testing.T) {
	t.Run("tree", func(t *testing.T) {
		m := newSized(t, testDeps(t), 120, 40)
		m = drain(t, m, m.Init())

		// The tree spends two rows on its own header before the first node.
		m = update(t, m, click(m.treeRect.Min.X, m.treeRect.Min.Y+2))
		if node, ok := m.tree.Selected(); !ok || node.Path != "main.go" {
			t.Errorf("Selected() = %q (%v), want main.go", node.Path, ok)
		}
	})

	t.Run("docker", func(t *testing.T) {
		deps := testDeps(t)
		twoContainersDocker(t, deps)

		m := newSized(t, deps, 120, 40)
		m, _ = press(t, m, typed('3'))
		m, cmd := press(t, m, typed('r'))
		m = drain(t, m, cmd)

		if title := dockerTitle(m); !strings.Contains(title, "CONTENEDORES") {
			t.Fatalf("docker header = %q, want the contextual title", title)
		}

		// Two header rows, then one row per container.
		m = update(t, m, click(m.dockerRect.Min.X, m.dockerRect.Min.Y+3))
		rows := strings.Split(m.View().Content, "\n")
		if row := plainCells(rows[m.dockerRect.Min.Y+3]); !strings.Contains(row, "▏") || !strings.Contains(row, "db") {
			t.Errorf("selected row = %q, want db marked", row)
		}
	})

	t.Run("git", func(t *testing.T) {
		deps := testDeps(t)
		git := twoFilesGit(t, deps)

		m := newSized(t, deps, 120, 40)
		m = drain(t, m, m.Init())
		m = update(t, m, typed('2'))

		list := m.git.ListBounds()
		m = update(t, m, click(list.Min.X, list.Min.Y))

		model, cmd := press(t, m, typed('s'))
		model = drain(t, model, cmd)

		if got := lastStagePaths(t, git); len(got) != 1 || got[0] != "main.go" {
			t.Errorf("Stage paths = %q, want the first row", got)
		}
		if model.git.CapturesInput() {
			t.Error("CapturesInput() = true, want the stage done")
		}
	})
}
