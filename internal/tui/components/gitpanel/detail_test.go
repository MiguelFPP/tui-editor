package gitpanel

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/MiguelFPP/tui-editor/internal/domain"
	"github.com/MiguelFPP/tui-editor/internal/testutil/fakes"
)

// detailPanel opens the panel on the History section with Show wired to answer.
func detailPanel(t *testing.T, show func(context.Context, string) (domain.CommitDetail, error)) (Model, *fakes.GitService) {
	t.Helper()

	git := gitFake(t)
	git.OnShow = show
	m := open(t, git)
	m.SetSize(120, 20)

	return goTo(t, m, History), git
}

// detailAnswer builds a commit detail with one hunk, the shape Show returns.
func detailAnswer(hash string) domain.CommitDetail {
	return domain.CommitDetail{
		Commit: domain.Commit{
			Hash:      hash,
			ShortHash: hash[:7],
			Author:    "Test User",
			Subject:   "arregla el detalle",
			Date:      time.Date(2026, 11, 30, 10, 30, 0, 0, time.UTC),
		},
		Body: "cuerpo del commit",
		Files: []domain.Diff{{
			Path:      "normal.txt",
			Additions: 1,
			Deletions: 1,
			Hunks: []domain.DiffHunk{{
				Header:   "@@ -1,2 +1,2 @@",
				OldStart: 1, OldLines: 2, NewStart: 1, NewLines: 2,
				Lines: []domain.DiffLine{
					{Kind: domain.Context, Text: "uno", OldLine: 1, NewLine: 1},
					{Kind: domain.Removed, Text: "dos", OldLine: 2},
					{Kind: domain.Added, Text: "DOS", NewLine: 2},
				},
			}},
		}},
	}
}

func TestEnterOnHistoryOpensTheCommitDetail(t *testing.T) {
	m, git := detailPanel(t, func(_ context.Context, hash string) (domain.CommitDetail, error) {
		return detailAnswer(hash), nil
	})

	m = press(t, m, key(tea.KeyEnter))

	if !m.detail.open {
		t.Fatal("detail.open = false, want the commit detail open")
	}
	if !m.detail.loaded {
		t.Error("detail.loaded = false, want the answer recorded")
	}
	if m.detail.loading {
		t.Error("detail.loading = true, want the answer already applied")
	}
	if m.detail.err != nil {
		t.Fatalf("detail.err = %v, want nil", m.detail.err)
	}
	if got := git.CallCount("Show"); got != 1 {
		t.Errorf("Show calls = %d, want 1", got)
	}

	body := plain(strings.Join(m.detail.body, "\n"))
	for _, want := range []string{"arregla el detalle", "Test User", "normal.txt"} {
		if !strings.Contains(body, want) {
			t.Errorf("detail body = %q, want %q", body, want)
		}
	}

	footer := plain(m.detailFooterText())
	for _, want := range []string{"esc vuelve", "1 archivo", "+1 -1"} {
		if !strings.Contains(footer, want) {
			t.Errorf("footer = %q, want %q", footer, want)
		}
	}
}

func TestEscapeClosesTheCommitDetail(t *testing.T) {
	m, _ := detailPanel(t, func(_ context.Context, hash string) (domain.CommitDetail, error) {
		return detailAnswer(hash), nil
	})
	m = press(t, m, key(tea.KeyEnter))
	m = press(t, m, key(tea.KeyEsc))

	if m.detail.open {
		t.Fatal("detail.open = true after esc, want the detail closed")
	}
	if got := m.Section(); got != History {
		t.Errorf("Section() = %v, want History", got)
	}

	body := plain(strings.Join(m.body(), "\n"))
	if !strings.Contains(body, "tercer commit") {
		t.Errorf("body = %q, want the commit list back", body)
	}
	if view := plain(m.View()); strings.Contains(view, "esc vuelve") {
		t.Errorf("View() = %q, want the detail footer gone", view)
	}
}

func TestDetailDownScrollsTheViewNotTheHistoryCursor(t *testing.T) {
	m, _ := detailPanel(t, func(_ context.Context, hash string) (domain.CommitDetail, error) {
		return domain.CommitDetail{
			Commit: domain.Commit{Hash: hash, ShortHash: hash[:7], Author: "Test User", Subject: "commit largo"},
			Body:   strings.Repeat("línea del cuerpo\n", 40),
		}, nil
	})
	m = press(t, m, key(tea.KeyEnter))

	cursor := m.cursors[History]
	m = press(t, m, key(tea.KeyDown))

	if m.detail.scroll == 0 {
		t.Error("detail.scroll = 0, want the detail scrolled")
	}
	if m.cursors[History] != cursor {
		t.Errorf("cursors[History] = %d, want %d untouched", m.cursors[History], cursor)
	}
}

func TestDetailShowsTheShowFailure(t *testing.T) {
	m, _ := detailPanel(t, func(context.Context, string) (domain.CommitDetail, error) {
		return domain.CommitDetail{}, fmt.Errorf("git: Show: %w", domain.ErrNotFound)
	})
	m = press(t, m, key(tea.KeyEnter))

	if m.detail.err == nil {
		t.Fatal("detail.err = nil, want the Show failure")
	}
	if m.detail.loaded {
		t.Error("detail.loaded = true, want a failed answer not marked as loaded")
	}
	if body := plain(strings.Join(m.detail.body, "\n")); !strings.Contains(body, "error:") {
		t.Errorf("detail body = %q, want the error line", body)
	}
}

func TestDetailWithoutServiceReportsIt(t *testing.T) {
	m, _ := detailPanel(t, func(context.Context, string) (domain.CommitDetail, error) {
		return domain.CommitDetail{}, nil
	})
	m.git = nil

	m = press(t, m, key(tea.KeyEnter))

	if m.detail.err == nil {
		t.Fatal("detail.err = nil, want the missing-service error")
	}
	if body := plain(strings.Join(m.detail.body, "\n")); !strings.Contains(body, "servicio de git no configurado") {
		t.Errorf("detail body = %q, want the missing-service message", body)
	}
}

func TestStaleCommitDetailAnswerIsIgnored(t *testing.T) {
	m, _ := detailPanel(t, func(_ context.Context, hash string) (domain.CommitDetail, error) {
		return detailAnswer(hash), nil
	})
	m = press(t, m, key(tea.KeyEnter))

	before := m.detail.data.Commit.Hash

	next, cmd := m.Update(commitDetailMsg{
		seq:    m.seqs.detail - 1,
		detail: domain.CommitDetail{Commit: domain.Commit{Hash: "viejo", ShortHash: "viejo"}},
	})
	if cmd != nil {
		t.Errorf("Update() command = %v, want nil", cmd)
	}
	if got := next.detail.data.Commit.Hash; got != before {
		t.Errorf("detail.Commit.Hash = %q, want %q", got, before)
	}
}

// TestEmptyCommitDetailKeepsItsAnswer covers a detail without hash, body or files: the explicit
// loaded flag still records the answer, so a resize keeps rendering it.
func TestEmptyCommitDetailKeepsItsAnswer(t *testing.T) {
	m, _ := detailPanel(t, func(context.Context, string) (domain.CommitDetail, error) {
		return domain.CommitDetail{}, nil
	})
	m = press(t, m, key(tea.KeyEnter))

	if !m.detail.loaded {
		t.Error("detail.loaded = false, want the answer recorded without a hash")
	}
	if body := plain(strings.Join(m.detail.body, "\n")); !strings.Contains(body, "sin archivos") {
		t.Errorf("detail body = %q, want the empty-commit notice", body)
	}
}

// TestDetailClosesTheHelp makes the first key after opening go to the detail, not to the overlay
// that would otherwise hide it.
func TestDetailClosesTheHelp(t *testing.T) {
	m, _ := detailPanel(t, func(_ context.Context, hash string) (domain.CommitDetail, error) {
		return detailAnswer(hash), nil
	})
	m = press(t, m, key('?'))

	if !m.help {
		t.Fatal("help = false after ?, want the overlay open")
	}

	m = press(t, m, key(tea.KeyEnter))

	if m.help {
		t.Error("help = true, want the overlay closed by the detail")
	}
	if !m.detail.open {
		t.Error("detail.open = false, want the commit detail open")
	}
}
