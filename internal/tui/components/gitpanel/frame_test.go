package gitpanel

import (
	"strings"
	"testing"

	"github.com/MiguelFPP/tui-editor/internal/tui/styles"
)

// TestSplitBodyUsesOneDivider checks that the columns share a single divider, not two frames.
func TestSplitBodyUsesOneDivider(t *testing.T) {
	m := open(t, gitFake(t))
	m.SetSize(120, 20)

	if !m.split {
		t.Fatal("120 cells must split")
	}

	body := m.body()
	top := plain(body[0])

	if strings.Contains(top, "╭") || strings.Contains(top, "╮") {
		t.Errorf("top row = %q, want no rounded frame", top)
	}

	for index, line := range body {
		if got := len([]rune(plain(line))); got != m.width {
			t.Errorf("row %d width = %d, want %d", index, got, m.width)
		}
	}

	// The divider sits exactly at the end of the list column.
	if got := []rune(plain(body[0]))[m.listW]; got != '│' {
		t.Errorf("divider cell = %q, want │", got)
	}
}

// TestListColumnKeepsItsHeaders checks the left column stacks both groups and counts each one.
func TestListColumnKeepsItsHeaders(t *testing.T) {
	m := open(t, gitFake(t))
	m.SetSize(120, 20)

	body := plain(strings.Join(m.body(), "\n"))
	for _, want := range []string{"CAMBIOS · 3", "PREPARADOS · 2"} {
		if !strings.Contains(body, want) {
			t.Errorf("body = %q, want %q", body, want)
		}
	}

	header := plain(m.body()[0])
	if !strings.HasPrefix(header, "CAMBIOS · 3") {
		t.Errorf("header row = %q, want the worktree group at the top of the list", header)
	}
}

// TestListClickLandsOnTheRowUnderTheCursorAfterFraming guards the new offsets.
func TestListClickLandsOnTheRowUnderTheCursorAfterFraming(t *testing.T) {
	m := open(t, gitFake(t))
	m.SetSize(120, 20)

	if !m.split {
		t.Fatal("120 cells must split")
	}

	// The first visible row is the CAMBIOS group header: the click is ignored.
	x := m.listRect.Min.X + 1
	header := clickAt(t, m, x, m.listRect.Min.Y)
	if got := header.cursors[Changes]; got != 1 {
		t.Errorf("cursors[Changes] = %d after clicking the group header, want 1", got)
	}

	// The second visible row is the first file of the group.
	next := clickAt(t, header, x, header.listRect.Min.Y+1)
	if got := next.cursors[Changes]; got != 1 {
		t.Errorf("cursors[Changes] = %d, want 1", got)
	}

	// The PREPARADOS header sits between both groups and is not selectable.
	prepared := clickAt(t, next, x, next.listRect.Min.Y+4)
	if got := prepared.cursors[Changes]; got != 1 {
		t.Errorf("cursors[Changes] = %d after clicking the prepared header, want 1", got)
	}
}

// TestSingleModeStillHasNoInnerFrames keeps the pre-frame render below the threshold.
func TestSingleModeStillHasNoInnerFrames(t *testing.T) {
	m := open(t, gitFake(t))
	m.SetSize(80, 16)

	if m.split {
		t.Fatal("80 cells must stay in one column")
	}

	body := strings.Join(m.body(), "\n")
	if strings.Contains(plain(body), "╭") {
		t.Errorf("body = %q, want no inner frames in single mode", plain(body))
	}
	if got := m.listRect.Dx(); got != m.width {
		t.Errorf("listRect width = %d, want the whole panel", got)
	}
}

// TestFramesFallBackWithoutRoomAvoidsAPanicOnTinyPanels.
func TestFramesFallBackWithoutRoom(t *testing.T) {
	for _, size := range []struct{ width, height int }{{100, 4}, {100, 3}, {60, 6}} {
		m := open(t, gitFake(t))
		m.SetSize(size.width, size.height)

		body := m.body()
		if got, want := len(body), m.bodyHeight(); got != want {
			t.Errorf("%dx%d: body rows = %d, want %d", size.width, size.height, got, want)
		}
	}
}

// TestFrameColumnFitsContent isolates the frame helper.
func TestFrameColumnFitsContent(t *testing.T) {
	rows := []string{"uno", "dos", "tres"}
	framed := frameColumn(rows, 12, 5)

	if len(framed) != 5 {
		t.Fatalf("frameColumn() = %d rows, want 5", len(framed))
	}
	for index, line := range framed {
		if got := len([]rune(plain(line))); got != 12 {
			t.Errorf("row %d width = %d, want 12", index, got)
		}
	}

	first, last := []rune(plain(framed[0])), []rune(plain(framed[4]))
	if first[0] != '╭' || last[0] != '╰' {
		t.Errorf("frame = %q, want rounded corners", plain(strings.Join(framed, "\n")))
	}

	// Without room for a frame the content is clipped and padded instead.
	tiny := frameColumn(rows, 2, 2)
	if len(tiny) != 2 {
		t.Fatalf("frameColumn() = %d rows, want 2", len(tiny))
	}
	if strings.Contains(plain(strings.Join(tiny, "")), "╭") {
		t.Error("a 2x2 area must not draw a frame")
	}
}

// TestBorderTokenIsTheFrame keeps the helper tied to the shared palette.
func TestBorderTokenIsTheFrame(t *testing.T) {
	if styles.Border.GetBorderStyle().Top == "" {
		t.Fatal("styles.Border has no top border")
	}
}
