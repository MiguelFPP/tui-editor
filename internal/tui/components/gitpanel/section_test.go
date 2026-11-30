package gitpanel

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// TestSectionChangeDropsTheSplit recalculates the geometry before switching sections: a wide panel
// must leave the two-column shape as soon as the active section is not Cambios or Diff.
func TestSectionChangeDropsTheSplit(t *testing.T) {
	for _, section := range []Section{Branches, Stash, History} {
		t.Run(section.String(), func(t *testing.T) {
			m := open(t, gitFake(t))
			m.SetSize(120, 20)

			if !m.split {
				t.Fatal("120 cells must split in Cambios")
			}

			m = goTo(t, m, section)

			if m.split {
				t.Errorf("split = true in %v, want one column", section)
			}
			if m.split != m.splitNow() {
				t.Errorf("split = %v, splitNow() = %v, want them equal", m.split, m.splitNow())
			}

			m = goTo(t, m, Changes)
			if !m.split {
				t.Errorf("split = false back in Cambios, want the two columns restored")
			}

			m = goTo(t, m, Diff)
			if !m.split {
				t.Errorf("split = false in Diff, want the two columns restored")
			}
		})
	}
}

// TestBackRestoresTheSplit returns to Cambios from every one-column section with the two-column
// shape restored on a wide panel.
func TestBackRestoresTheSplit(t *testing.T) {
	for _, section := range []Section{Branches, Stash, History} {
		t.Run(section.String(), func(t *testing.T) {
			m := open(t, gitFake(t))
			m.SetSize(120, 20)
			m = goTo(t, m, section)

			if m.split {
				t.Fatalf("split = true in %v, want one column", section)
			}

			m = press(t, m, key(tea.KeyEsc))

			if got := m.Section(); got != Changes {
				t.Fatalf("Section() = %v, want Changes", got)
			}
			if !m.split {
				t.Error("split = false back in Cambios, want the two-column layout")
			}
		})
	}
}

// TestBranchesKeyboardAfterSplit renders the branch list itself, not the frozen change list plus
// the diff preview.
func TestBranchesKeyboardAfterSplit(t *testing.T) {
	m := open(t, gitFake(t))
	m.SetSize(120, 20)
	m = goTo(t, m, Branches)

	before := m.cursors[Branches]
	m = press(t, m, key(tea.KeyDown))

	if got := m.cursors[Branches]; got != before+1 {
		t.Fatalf("cursors[Branches] = %d, want %d", got, before+1)
	}

	body := plain(strings.Join(m.body(), "\n"))
	if strings.Contains(body, "│") {
		t.Errorf("body = %q, want no column divider", body)
	}
	if strings.Contains(body, "sin diff") {
		t.Errorf("body = %q, want no diff placeholder", body)
	}
}

// TestBranchesWheelAfterSplit scrolls the branch offset, never the hidden change list.
func TestBranchesWheelAfterSplit(t *testing.T) {
	m := open(t, gitFake(t))
	m.SetSize(120, 5)
	m = goTo(t, m, Branches)

	beforeList := m.scrollList
	m = wheelAt(t, m, 1, bodyRowY(0, 0), false)

	if m.offsets[Branches] == 0 {
		t.Error("offsets[Branches] = 0 after the wheel, want the branch list scrolled")
	}
	if m.scrollList != beforeList {
		t.Errorf("scrollList = %d, want %d untouched", m.scrollList, beforeList)
	}
}

// TestBranchesClickAfterSplit selects a branch row instead of a change row.
func TestBranchesClickAfterSplit(t *testing.T) {
	m := open(t, gitFake(t))
	m.SetSize(120, 20)
	m = goTo(t, m, Branches)

	beforeChanges := m.cursors[Changes]
	m = clickAt(t, m, 5, bodyRowY(0, 2))

	if got := m.cursors[Branches]; got != 2 {
		t.Errorf("cursors[Branches] = %d, want 2", got)
	}
	if m.cursors[Changes] != beforeChanges {
		t.Errorf("cursors[Changes] = %d, want %d untouched", m.cursors[Changes], beforeChanges)
	}
}
