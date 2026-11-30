package gitpanel

import (
	"context"
	"fmt"
	"image"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/MiguelFPP/tui-editor/internal/domain"
	"github.com/MiguelFPP/tui-editor/internal/ports"
	"github.com/MiguelFPP/tui-editor/internal/tui/keymap"
)

// Update applies one message; every read and every write goes through a command, never inline.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.SetSize(msg.Width, msg.Height)
	case statusLoadedMsg:
		m.applyStatus(msg)
	case pollStatusMsg:
		return m, m.applyPollStatus(msg)
	case tickMsg:
		return m, m.onTick(msg)
	case branchesLoadedMsg:
		m.applyBranches(msg)
	case stashesLoadedMsg:
		m.applyStashes(msg)
	case historyLoadedMsg:
		m.applyHistory(msg)
	case commitDetailMsg:
		m.applyCommitDetail(msg)
	case diffLoadedMsg:
		return m, m.applyDiff(msg)
	case sidesLoadedMsg:
		m.applySides(msg)
	case writeDoneMsg:
		return m, m.applyWriteDone(msg)
	case tea.KeyPressMsg:
		return m, m.handleKey(msg)
	case tea.MouseClickMsg:
		return m, m.handleClick(msg.Mouse())
	case tea.MouseMotionMsg:
		return m, m.handleMotion(msg)
	case tea.MouseReleaseMsg:
		return m, m.handleRelease()
	case tea.MouseWheelMsg:
		m.handleWheel(msg.Mouse())
	default:
		// The modals get everything the panel does not own, like their cursor blink.
		if m.commit.open {
			return m, m.updateCommit(msg)
		}
		if m.prompt.open {
			return m, m.updatePrompt(msg)
		}
	}

	return m, nil
}

// handleWheel scrolls the active section without moving its cursor; in split mode it scrolls the
// column under the pointer.
func (m *Model) handleWheel(ev tea.Mouse) {
	delta := 0
	switch ev.Button {
	case tea.MouseWheelUp:
		delta = -wheelStep
	case tea.MouseWheelDown:
		delta = wheelStep
	default:
		return
	}

	if m.detail.open {
		m.scrollDetail(delta)

		return
	}

	if m.split {
		point := image.Pt(ev.X, ev.Y)
		switch {
		case point.In(m.listRect):
			m.scrollListBy(delta)
		case point.In(m.previewRect):
			m.scrollPreviewBy(delta)
		}

		return
	}

	// A solo column scrolls the section, or the preview when the list is collapsed.
	if m.listCollapsed {
		m.scrollPreviewBy(delta)

		return
	}

	m.offsets[m.section] += delta
	rows := len(m.rows(m.section))
	m.offsets[m.section] = min(max(m.offsets[m.section], 0), max(rows-m.bodyHeight(), 0))
}

// handleClick selects the row under the cursor. In split mode each column owns its own cursor, so a
// click on the preview moves the hunk cursor and never changes the selected file.
func (m *Model) handleClick(ev tea.Mouse) tea.Cmd {
	if ev.Button != tea.MouseLeft || m.help || m.detail.open || m.CapturesInput() {
		return nil
	}

	point := image.Pt(ev.X, ev.Y)
	if section, ok := m.tabAt(point); ok {
		return m.showSection(section)
	}

	if m.onSplitter(point) {
		m.startDrag()

		return nil
	}
	m.cancelDrag()

	if m.split {
		return m.clickColumn(point)
	}

	row, ok := m.rowAt(point)
	if !ok {
		return nil
	}

	m.cursors[m.section] = row
	m.scrollToCursor(m.section)
	if m.section == Diff {
		if hunk, ok := m.hunkAt(row); ok {
			m.hunkCursor = hunk
		}
	}

	return nil
}

// clickColumn routes a click of the split body to the column that owns the point.
func (m *Model) clickColumn(point image.Point) tea.Cmd {
	if row, ok := m.listRowAt(point); ok {
		m.cursors[Changes] = row
		m.scrollListToCursor()

		return nil
	}

	row, ok := m.previewRowAt(point)
	if !ok {
		return nil
	}
	if hunk, ok := m.hunkAt(row); ok {
		m.hunkCursor = hunk
	}

	return nil
}

// handleMotion resizes the columns while the border is dragged.
func (m *Model) handleMotion(msg tea.MouseMotionMsg) tea.Cmd {
	if m.detail.open {
		return nil
	}
	if !m.dragging {
		return nil
	}
	if !m.split {
		m.cancelDrag()

		return nil
	}

	m.dragTo(msg.X)

	return nil
}

// handleRelease ends the drag and persists the width once, only when the border moved.
func (m *Model) handleRelease() tea.Cmd {
	if m.detail.open {
		return nil
	}
	if !m.dragging {
		return nil
	}

	m.dragging = false
	if !m.dragDirty {
		return nil
	}

	m.dragDirty = false

	return m.saveLayoutCmd()
}

// saveLayoutCmd persists the layout fields, when a save seam is wired.
func (m *Model) saveLayoutCmd() tea.Cmd {
	save := m.saveLayout
	if save == nil {
		return nil
	}

	layout, width, collapsed := m.layout, m.listWidth, m.listCollapsed

	return func() tea.Msg { return LayoutSavedMsg{Err: save(layout, width, collapsed)} }
}

// toggleList hides or shows the change list, leaving the preview with the whole width.
func (m *Model) toggleList() tea.Cmd {
	if m.layout == LayoutSingle && !m.listCollapsed {
		return nil // there is no second column to hand the width to
	}
	if !m.split && !m.listCollapsed {
		return nil // the panel is too narrow for two columns: nothing to collapse
	}

	m.listCollapsed = !m.listCollapsed
	if m.listCollapsed {
		m.cancelDrag()
	}
	m.sync()

	return m.saveLayoutCmd()
}

// SetActive starts or stops the conditional poller: it only runs while the Git tab is visible, so
// an edit made by an external editor or an agentic harness reaches the panel without pressing r.
func (m *Model) SetActive(active bool) tea.Cmd {
	if !active {
		m.pollOn = false
		m.tickGen++ // invalidates the ticks already scheduled

		return nil
	}
	if m.pollOn {
		return nil
	}

	m.pollOn = true
	m.tickGen++

	// The immediate read makes entering the tab show the current worktree, not the cached one.
	return tea.Batch(m.pollStatus(), m.scheduleTick())
}

// scheduleTick arms the next tick of the current generation, or nothing while inactive.
func (m Model) scheduleTick() tea.Cmd {
	if !m.pollOn {
		return nil
	}

	gen := m.tickGen

	return tea.Tick(m.interval, func(time.Time) tea.Msg { return tickMsg{gen: gen} })
}

// onTick starts at most one quiet read per period; a write or a manual read in flight, or a poll
// still pending, skips the tick, but the next period is always armed so the poller never stalls.
func (m *Model) onTick(msg tickMsg) tea.Cmd {
	if !m.pollOn || msg.gen != m.tickGen {
		return nil // inactive or stale generation: no read and no new tick
	}
	if m.writing || m.polling || m.loading.status {
		return m.scheduleTick()
	}

	return tea.Batch(m.pollStatus(), m.scheduleTick())
}

// pollStatus reads the working tree without touching the loading flags: a tick must neither show
// "cargando…" nor keep the status bar spinner turning.
func (m *Model) pollStatus() tea.Cmd {
	m.seqs.poll++
	m.polling = true

	return pollStatus(m.git, m.seqs.poll, m.seqs.status)
}

// applyPollStatus adopts the status only when it changed, and then catches up with whatever the
// new snapshot invalidates. A failed poll is dropped: it is not evidence that the tree is clean,
// and a manual read that started after this one already owns the panel.
func (m *Model) applyPollStatus(msg pollStatusMsg) tea.Cmd {
	if msg.seq != m.seqs.poll {
		return nil
	}

	m.polling = false
	if msg.err != nil {
		return nil
	}
	if msg.epoch != m.seqs.status {
		return nil // a manual refresh took over while this read was in flight
	}
	if m.status.Equal(msg.status) {
		return nil // nothing changed: no mutation and no extra read
	}

	refsChanged := !m.status.SameRefs(msg.status)
	m.status = msg.status
	m.clamp(Changes)

	commands := make([]tea.Cmd, 0, 2)
	if refsChanged {
		commands = append(commands, m.branchesQuiet())
	}
	if m.loaded {
		commands = append(commands, m.loadDiffQuiet(m.request.Path))
	}

	return tea.Batch(commands...)
}

// handleKey routes the keyboard of the open modal first, then resolves the key against the Git
// scope of the registry.
func (m *Model) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	switch {
	case m.confirm.open:
		return m.handleConfirmKey(msg)
	case m.prompt.open:
		return m.handlePromptKey(msg)
	case m.commit.open:
		return m.handleCommitKey(msg)
	case m.detail.open:
		return m.handleDetailKey(msg)
	}

	action, ok := m.keys.Match(keymap.ScopeGit, msg.String())
	if !ok {
		return nil
	}

	switch action {
	case keymap.ActionGitSectionNext:
		return m.goSection(1)
	case keymap.ActionGitSectionPrev:
		return m.goSection(-1)
	case keymap.ActionGitUp:
		m.moveCursor(-1)
	case keymap.ActionGitDown:
		m.moveCursor(1)
	case keymap.ActionGitActivate:
		return m.activate()
	case keymap.ActionGitDiff:
		return m.toggleStaged()
	case keymap.ActionGitStage:
		return m.stageKey()
	case keymap.ActionGitUnstage:
		return m.unstageKey()
	case keymap.ActionGitCommit:
		return m.openCommit()
	case keymap.ActionGitNewBranch:
		return m.openNewBranch()
	case keymap.ActionGitDeleteBranch:
		return m.destructiveKey()
	case keymap.ActionGitMerge:
		return m.mergeKey()
	case keymap.ActionGitStash:
		return m.stashKey()
	case keymap.ActionGitResolve:
		return m.resolveKey(domain.Ours)
	case keymap.ActionGitResolveTheirs:
		return m.resolveKey(domain.Theirs)
	case keymap.ActionGitAbortMerge:
		return m.openAbortMerge()
	case keymap.ActionGitFetch:
		return m.fetchKey()
	case keymap.ActionGitPull:
		return m.pullKey()
	case keymap.ActionGitPush:
		return m.pushKey()
	case keymap.ActionGitHunkPrev:
		m.moveHunk(-1)
	case keymap.ActionGitHunkNext:
		m.moveHunk(1)
	case keymap.ActionGitHunkToggle:
		m.toggleHunk()
	case keymap.ActionGitRefresh:
		return m.Refresh()
	case keymap.ActionGitBack:
		m.back()
	case keymap.ActionGitHelp:
		m.help = !m.help
	case keymap.ActionGitLayoutToggle:
		return m.toggleLayout()
	case keymap.ActionGitWidthShrink:
		m.resizeList(-widthStep)

		return m.saveLayoutCmd()
	case keymap.ActionGitWidthGrow:
		m.resizeList(widthStep)

		return m.saveLayoutCmd()
	case keymap.ActionGitToggleList:
		return m.toggleList()
	}

	return nil
}

// handleDetailKey drives the commit detail: esc or enter go back and the arrows scroll it.
func (m *Model) handleDetailKey(msg tea.KeyPressMsg) tea.Cmd {
	action, ok := m.keys.Match(keymap.ScopeGit, msg.String())
	if !ok {
		return nil
	}

	switch action {
	case keymap.ActionGitBack, keymap.ActionGitActivate:
		m.closeDetail()
	case keymap.ActionGitUp:
		m.scrollDetail(-1)
	case keymap.ActionGitDown:
		m.scrollDetail(1)
	}

	return nil
}

// scrollDetail moves the window of the commit detail inside its rendered rows.
func (m *Model) scrollDetail(delta int) {
	m.detail.scroll = m.clampOffset(m.detail.scroll+delta, len(m.detail.body), m.bodyHeight())
}

// closeDetail leaves the commit detail on the history list it came from.
func (m *Model) closeDetail() {
	m.detail = detailState{}
}

// toggleLayout alternates between one and two columns and persists the choice.
func (m *Model) toggleLayout() tea.Cmd {
	if m.layout == LayoutSingle {
		m.layout = LayoutSplit
	} else {
		m.layout = LayoutSingle
	}

	m.scrollList, m.scrollPreview = 0, 0
	m.sync()

	return m.saveLayoutCmd()
}

// stageKey stages the selected file, or the marked hunks of the worktree diff.
func (m *Model) stageKey() tea.Cmd {
	if m.section == Diff {
		return m.stageHunks()
	}

	return m.stageFile()
}

// unstageKey unstages the selected file, or the marked hunks of the staged diff.
func (m *Model) unstageKey() tea.Cmd {
	if m.section == Diff {
		return m.unstageHunks()
	}

	return m.unstageFile()
}

// goSection moves the focus and loads the sections that are read on demand.
func (m *Model) goSection(delta int) tea.Cmd {
	return m.showSection(Section((int(m.section) + delta + sectionCount) % sectionCount))
}

// showSection focuses one section and loads the ones that are read on demand.
func (m *Model) showSection(section Section) tea.Cmd {
	m.section = section
	m.sync()

	switch section {
	case Stash:
		if !m.stashesLoaded {
			m.stashesLoaded = true

			return m.reloadStashes()
		}
	case History:
		if !m.historyLoaded {
			m.historyLoaded = true

			return m.reloadHistory()
		}
	}

	return nil
}

func (m *Model) moveCursor(delta int) {
	rows := len(m.rows(m.section))
	if rows == 0 {
		return
	}

	if m.section == Changes {
		m.cursors[Changes] = m.stepChangeCursor(m.cursors[Changes], delta, rows)
	} else {
		m.cursors[m.section] = min(max(m.cursors[m.section]+delta, 0), rows-1)
	}
	m.scrollToCursor(m.section)

	// The left column of the split body follows the cursor of the Changes section.
	if m.split && m.section == Changes {
		m.scrollListToCursor()
	}
}

// activate opens the diff of the selected file, checks out the selected branch, applies the
// selected stash, or opens the detail of the selected commit.
func (m *Model) activate() tea.Cmd {
	switch m.section {
	case Changes:
		entry, ok := m.selectedEntry()
		if !ok {
			return nil
		}

		// The group decides the side of the index the diff is read from.
		m.staged = entry.staged

		return m.loadDiff(entry.file.Path)
	case Branches:
		return m.checkoutKey()
	case Stash:
		return m.stashApplyKey()
	case History:
		commit, ok := m.selectedCommit()
		if !ok {
			return nil
		}

		return m.loadCommitDetail(commit)
	default:
		return nil
	}
}

// destructiveKey asks for confirmation before removing the selected branch or stash.
func (m *Model) destructiveKey() tea.Cmd {
	switch m.section {
	case Branches:
		return m.openDeleteBranch()
	case Stash:
		return m.openStashDrop()
	default:
		return nil
	}
}

// toggleStaged switches between the worktree and the index, reloading the diff in place.
func (m *Model) toggleStaged() tea.Cmd {
	m.staged = !m.staged
	if !m.loaded {
		return nil
	}

	return m.loadDiff(m.request.Path)
}

// Refresh reads the status and the branches again, plus whatever is already loaded.
func (m *Model) Refresh() tea.Cmd {
	commands := make([]tea.Cmd, 0, 5)

	m.writeErr = nil // an explicit refresh clears the failure of the last write
	m.seqs.status++
	m.loading.status = true
	commands = append(commands, loadStatus(m.git, m.seqs.status))

	m.seqs.branches++
	m.loading.branches = true
	commands = append(commands, loadBranches(m.git, m.seqs.branches))

	if m.historyLoaded {
		commands = append(commands, m.reloadHistory())
	}
	if m.stashesLoaded {
		commands = append(commands, m.reloadStashes())
	}
	if m.loaded {
		commands = append(commands, m.loadDiff(m.request.Path))
	}

	return tea.Batch(commands...)
}

// refreshAfterWrite reloads everything a successful write may have changed.
func (m *Model) refreshAfterWrite(forceHistory bool) tea.Cmd {
	if m.git == nil {
		return nil
	}

	commands := make([]tea.Cmd, 0, 5)

	m.seqs.status++
	m.loading.status = true
	m.errs.status = nil
	commands = append(commands, loadStatus(m.git, m.seqs.status))

	m.seqs.branches++
	m.loading.branches = true
	m.errs.branches = nil
	commands = append(commands, loadBranches(m.git, m.seqs.branches))

	if m.loaded {
		commands = append(commands, m.loadDiff(m.request.Path))
	}
	if forceHistory || m.historyLoaded {
		m.historyLoaded = true
		commands = append(commands, m.reloadHistory())
	}
	if m.stashesLoaded {
		commands = append(commands, m.reloadStashes())
	}

	return tea.Batch(commands...)
}

// beginWrite marks the panel as writing and returns the command that performs it.
func (m *Model) beginWrite(op string, run func(context.Context, ports.GitService) error) tea.Cmd {
	return m.startWrite(op, func(ctx context.Context, git ports.GitService) (string, error) {
		return "", run(ctx, git)
	})
}

// beginWriteNotice runs a write that also reports what to show once it succeeds.
func (m *Model) beginWriteNotice(op string, run func(context.Context, ports.GitService) (string, error)) tea.Cmd {
	return m.startWrite(op, run)
}

// startWrite serialises the writes of the panel: one at a time, the rest are ignored.
func (m *Model) startWrite(op string, run func(context.Context, ports.GitService) (string, error)) tea.Cmd {
	if m.writing {
		return nil
	}

	m.seqs.write++
	m.writing = true
	m.writeOp = op
	m.writeErr = nil
	m.notice = ""

	return writeCmd(m.git, m.seqs.write, op, run)
}

// applyWriteDone stores the outcome and, when it succeeded, refreshes the panel.
func (m *Model) applyWriteDone(msg writeDoneMsg) tea.Cmd {
	if msg.seq != m.seqs.write {
		return nil
	}

	m.writing = false
	m.writeOp = ""
	m.writeErr = msg.err
	if msg.err != nil {
		m.showWriteFailure(msg.op, msg.err)

		return nil // a failed write changed nothing, so there is nothing to reload
	}

	m.notice = msg.notice
	m.closeModals()
	m.resetHunks()

	return m.refreshAfterWrite(forcesHistory(msg.op))
}

// showWriteFailure mirrors the failure in the modal that started the write.
func (m *Model) showWriteFailure(op string, err error) {
	switch {
	case op == opCommit && m.commit.open:
		m.commit.err = err
	case m.prompt.open:
		m.prompt.err = err
	case m.confirm.open:
		m.confirm.err = err
	}
}

// closeModals closes the modals a successful write finishes.
func (m *Model) closeModals() {
	if m.commit.open {
		m.commit.open = false
		m.commit.err = nil
		m.commit.area.SetValue("")
	}

	m.cancelPrompt()
	m.confirm = confirmModal{}
}

// stageFile stages the selected entry, including the pre-image of a rename.
func (m *Model) stageFile() tea.Cmd {
	paths, ok := m.selectedPaths()
	if !ok {
		return nil
	}

	return m.beginWrite(opStage, func(ctx context.Context, git ports.GitService) error {
		return git.Stage(ctx, paths)
	})
}

// unstageFile takes the selected entry out of the index.
func (m *Model) unstageFile() tea.Cmd {
	paths, ok := m.selectedPaths()
	if !ok {
		return nil
	}

	return m.beginWrite(opUnstage, func(ctx context.Context, git ports.GitService) error {
		return git.Unstage(ctx, paths)
	})
}

// selectedPaths lists the paths of the entry under the cursor of the changes section.
func (m Model) selectedPaths() ([]domain.RelPath, bool) {
	if m.git == nil {
		return nil, false
	}

	file, ok := m.selectedFile()
	if !ok || file.Path.IsZero() {
		return nil, false
	}

	paths := []domain.RelPath{file.Path}
	if !file.OrigPath.IsZero() {
		paths = append(paths, file.OrigPath)
	}

	return paths, true
}

// stageHunks stages the marked hunks of the worktree diff.
func (m *Model) stageHunks() tea.Cmd {
	if m.staged {
		return nil
	}

	return m.applyHunks(true)
}

// unstageHunks takes the marked hunks of the staged diff out of the index.
func (m *Model) unstageHunks() tea.Cmd {
	if !m.staged {
		return nil
	}

	return m.applyHunks(false)
}

// applyHunks sends the marked hunks of the loaded diff through the port.
func (m *Model) applyHunks(stage bool) tea.Cmd {
	if m.git == nil || !m.loaded {
		return nil
	}

	hunks := m.selectedHunks()
	if len(hunks) == 0 {
		return nil
	}

	op, diff := opUnstageHunks, m.diff
	if stage {
		op = opStageHunks
	}

	return m.beginWrite(op, func(ctx context.Context, git ports.GitService) error {
		if stage {
			return git.StageHunks(ctx, diff, hunks)
		}

		return git.UnstageHunks(ctx, diff, hunks)
	})
}

// checkoutKey switches to the selected branch.
func (m *Model) checkoutKey() tea.Cmd {
	branch, ok := m.selectedBranch()
	if !ok || branch.Current {
		return nil
	}

	name := branch.Name

	return m.beginWrite(opCheckout, func(ctx context.Context, git ports.GitService) error {
		return git.Checkout(ctx, name)
	})
}

// openNewBranch asks for the name and the optional start point of a new branch.
func (m *Model) openNewBranch() tea.Cmd {
	if m.section != Branches || m.git == nil {
		return nil
	}

	return m.openPrompt(promptNewBranch)
}

// openPrompt shows the one-line prompt of one kind.
func (m *Model) openPrompt(kind promptKind) tea.Cmd {
	m.prompt = newPromptModal(kind, m.width)
	m.prompt.open = true

	return m.prompt.input.Focus()
}

// openDeleteBranch asks for confirmation before deleting the selected branch, never by force.
func (m *Model) openDeleteBranch() tea.Cmd {
	branch, ok := m.selectedBranch()
	if !ok || branch.Current {
		return nil
	}

	m.confirm = confirmModal{open: true, kind: confirmDeleteBranch, branch: branch.Name}

	return nil
}

// mergeKey merges the selected branch into the current one.
func (m *Model) mergeKey() tea.Cmd {
	if m.section != Branches {
		return nil
	}

	branch, ok := m.selectedBranch()
	if !ok || branch.Current {
		return nil
	}

	name := branch.Name

	return m.beginWriteNotice(opMerge, func(ctx context.Context, git ports.GitService) (string, error) {
		result, err := git.Merge(ctx, name)

		return mergeNotice(result), err
	})
}

// stashKey asks for the message of a new stash, or pops the selected entry.
func (m *Model) stashKey() tea.Cmd {
	switch m.section {
	case Changes:
		if m.git == nil {
			return nil
		}

		return m.openPrompt(promptStashMessage)
	case Stash:
		return m.stashPopKey()
	default:
		return nil
	}
}

// stashApplyKey restores the selected entry and keeps it in the list.
func (m *Model) stashApplyKey() tea.Cmd {
	index, ok := m.selectedStashIndex()
	if !ok {
		return nil
	}

	return m.beginWrite(opStashApply, func(ctx context.Context, git ports.GitService) error {
		return git.StashApply(ctx, index)
	})
}

// stashPopKey restores the selected entry and drops it when nothing conflicts.
func (m *Model) stashPopKey() tea.Cmd {
	index, ok := m.selectedStashIndex()
	if !ok {
		return nil
	}

	return m.beginWrite(opStashPop, func(ctx context.Context, git ports.GitService) error {
		return git.StashPop(ctx, index)
	})
}

// openStashDrop asks for confirmation before dropping the selected entry.
func (m *Model) openStashDrop() tea.Cmd {
	index, ok := m.selectedStashIndex()
	if !ok {
		return nil
	}

	m.confirm = confirmModal{open: true, kind: confirmStashDrop, index: index}

	return nil
}

// resolveKey stages one side of the selected conflicted file; nothing is resolved automatically.
func (m *Model) resolveKey(resolution domain.Resolution) tea.Cmd {
	if m.section != Changes {
		return nil
	}

	file, ok := m.selectedFile()
	if !ok || !file.Conflicted || file.Path.IsZero() {
		return nil
	}

	path := file.Path

	return m.beginWrite(opResolve, func(ctx context.Context, git ports.GitService) error {
		return git.ResolveConflict(ctx, path, resolution)
	})
}

// openAbortMerge asks for confirmation before undoing the merge in progress.
func (m *Model) openAbortMerge() tea.Cmd {
	if len(m.status.Conflicts()) == 0 {
		return nil
	}

	m.confirm = confirmModal{open: true, kind: confirmAbortMerge}

	return nil
}

// fetchKey downloads the remote refs.
func (m *Model) fetchKey() tea.Cmd {
	return m.beginWriteNotice(opFetch, func(ctx context.Context, git ports.GitService) (string, error) {
		return noticeFetch, git.Fetch(ctx)
	})
}

// pullKey fuses the upstream into the current branch.
func (m *Model) pullKey() tea.Cmd {
	return m.beginWriteNotice(opPull, func(ctx context.Context, git ports.GitService) (string, error) {
		result, err := git.Pull(ctx)

		return mergeNotice(result), err
	})
}

// pushKey publishes the current branch to its upstream.
func (m *Model) pushKey() tea.Cmd {
	return m.beginWriteNotice(opPush, func(ctx context.Context, git ports.GitService) (string, error) {
		return noticePush, git.Push(ctx)
	})
}

// openCommit shows the commit modal, keeping the draft of a previous escape.
func (m *Model) openCommit() tea.Cmd {
	if m.git == nil {
		return nil
	}

	m.commit.open = true
	m.commit.err = nil
	m.commit.area.SetWidth(modalWidth(m.width))
	m.commit.area.SetHeight(modalRows(m.height))

	return m.commit.area.Focus()
}

// handleCommitKey drives the modal: the textarea edits, ctrl+s commits and esc cancels.
func (m *Model) handleCommitKey(msg tea.KeyPressMsg) tea.Cmd {
	if action, ok := m.keys.Match(keymap.ScopeGitCommit, msg.String()); ok {
		switch action {
		case keymap.ActionGitCommitSave:
			return m.submitCommit()
		case keymap.ActionGitCommitCancel:
			if m.writing {
				return nil // the commit owns the modal until it answers
			}

			m.commit.open = false
			m.commit.err = nil

			return nil
		}
	}

	if key := msg.String(); key == "tab" || key == "shift+tab" {
		return nil // the modal traps the focus: tab never leaves it
	}

	return m.updateCommit(msg)
}

// updateCommit forwards one message to the commit editor.
func (m *Model) updateCommit(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd

	m.commit.area, cmd = m.commit.area.Update(msg)

	return cmd
}

// submitCommit sends the draft; an empty message never reaches git.
func (m *Model) submitCommit() tea.Cmd {
	if m.writing {
		return nil
	}

	message := m.commit.area.Value()
	if strings.TrimSpace(message) == "" {
		m.commit.err = fmt.Errorf("%w: el mensaje del commit está vacío", domain.ErrInvalidArgument)

		return nil
	}

	m.commit.err = nil

	return m.beginWrite(opCommit, func(ctx context.Context, git ports.GitService) error {
		return git.Commit(ctx, message)
	})
}

// handlePromptKey drives the one-line prompt: enter confirms and esc cancels.
func (m *Model) handlePromptKey(msg tea.KeyPressMsg) tea.Cmd {
	if action, ok := m.keys.Match(keymap.ScopeGitPrompt, msg.String()); ok {
		switch action {
		case keymap.ActionGitPromptConfirm:
			return m.submitPrompt()
		case keymap.ActionGitPromptCancel:
			if m.writing {
				return nil
			}

			m.cancelPrompt()

			return nil
		}
	}

	if key := msg.String(); key == "tab" || key == "shift+tab" {
		return nil // the modal traps the focus: tab never leaves it
	}

	return m.updatePrompt(msg)
}

// updatePrompt forwards one message to the text input.
func (m *Model) updatePrompt(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd

	m.prompt.input, cmd = m.prompt.input.Update(msg)

	return cmd
}

// cancelPrompt closes the prompt without an answer.
func (m *Model) cancelPrompt() {
	m.prompt.open = false
	m.prompt.err = nil
	m.prompt.input.SetValue("")
}

// submitPrompt sends the value of the prompt; an unusable value never reaches git.
func (m *Model) submitPrompt() tea.Cmd {
	if m.writing {
		return nil
	}

	value := strings.TrimSpace(m.prompt.input.Value())

	switch m.prompt.kind {
	case promptNewBranch:
		return m.submitNewBranch(value)
	case promptStashMessage:
		return m.submitStashPush(value)
	default:
		return nil
	}
}

// submitNewBranch creates the branch of the prompt at its optional start point.
func (m *Model) submitNewBranch(value string) tea.Cmd {
	name, startPoint := splitBranch(value)
	if name == "" {
		m.prompt.err = fmt.Errorf("%w: el nombre de la rama está vacío", domain.ErrInvalidArgument)

		return nil
	}

	m.prompt.err = nil

	return m.beginWrite(opCreateBranch, func(ctx context.Context, git ports.GitService) error {
		return git.CreateBranch(ctx, name, startPoint)
	})
}

// splitBranch reads `nombre [punto de partida]` out of one prompt value.
func splitBranch(value string) (string, string) {
	fields := strings.Fields(value)
	switch len(fields) {
	case 0:
		return "", ""
	case 1:
		return fields[0], ""
	default:
		return fields[0], fields[1]
	}
}

// submitStashPush saves the tracked changes with the optional message of the prompt.
func (m *Model) submitStashPush(message string) tea.Cmd {
	m.prompt.err = nil

	return m.beginWrite(opStashPush, func(ctx context.Context, git ports.GitService) error {
		return git.StashPush(ctx, message)
	})
}

// handleConfirmKey resolves the confirmation: y or enter accepts, n or esc cancels.
func (m *Model) handleConfirmKey(msg tea.KeyPressMsg) tea.Cmd {
	action, ok := m.keys.Match(keymap.ScopeGitConfirm, msg.String())
	if !ok {
		return nil // every other key, tab included, is ignored: the confirmation keeps the focus
	}

	switch action {
	case keymap.ActionGitConfirmYes:
		return m.submitConfirm()
	case keymap.ActionGitConfirmNo:
		if m.writing {
			return nil
		}

		m.confirm = confirmModal{}
	}

	return nil
}

// submitConfirm starts the confirmed operation.
func (m *Model) submitConfirm() tea.Cmd {
	if m.writing {
		return nil
	}

	confirm := m.confirm

	switch confirm.kind {
	case confirmDeleteBranch:
		return m.beginWrite(opDeleteBranch, func(ctx context.Context, git ports.GitService) error {
			return git.DeleteBranch(ctx, confirm.branch, false)
		})
	case confirmStashDrop:
		return m.beginWrite(opStashDrop, func(ctx context.Context, git ports.GitService) error {
			return git.StashDrop(ctx, confirm.index)
		})
	case confirmAbortMerge:
		return m.beginWrite(opAbortMerge, func(ctx context.Context, git ports.GitService) error {
			return git.AbortMerge(ctx)
		})
	default:
		return nil
	}
}

// reloadHistory asks for the first page of history again.
func (m *Model) reloadHistory() tea.Cmd {
	m.seqs.history++
	m.loading.history = true
	m.errs.history = nil

	return loadHistory(m.git, m.seqs.history, domain.DefaultCommits)
}

// loadCommitDetail opens the full-page detail of one commit and reads it.
func (m *Model) loadCommitDetail(commit domain.Commit) tea.Cmd {
	m.help = false
	m.detail.open = true
	m.detail.loading = true
	m.detail.loaded = false
	m.detail.commit = commit
	m.detail.err = nil
	m.detail.data = domain.CommitDetail{}
	m.detail.body = nil
	m.detail.scroll = 0

	m.seqs.detail++
	m.detail.seq = m.seqs.detail

	m.detail.body = []string{m.detailLoadingRow()}

	return loadDetail(m.git, m.seqs.detail, commit.Hash)
}

// reloadStashes asks for the stash list again.
func (m *Model) reloadStashes() tea.Cmd {
	m.seqs.stashes++
	m.loading.stashes = true
	m.errs.stashes = nil

	return loadStashes(m.git, m.seqs.stashes)
}

// back closes the help or returns to the first section.
func (m *Model) back() {
	switch {
	case m.help:
		m.help = false
	case m.section != Changes:
		m.section = Changes
		m.sync()
	}
}

// loadDiff asks the port for one diff and remembers the request it belongs to.
func (m *Model) loadDiff(path domain.RelPath) tea.Cmd {
	request := domain.DiffRequest{Path: path, Staged: m.staged}

	m.request = request
	m.loaded = true
	m.loading.diff = true
	m.errs.diff = nil
	m.seqs.diff++

	return loadDiff(m.git, m.seqs.diff, request)
}

// loadDiffQuiet reloads the open diff after a poll without marking the panel as loading; the answer
// still goes through applyDiff, so a late one is dropped by its sequence.
func (m *Model) loadDiffQuiet(path domain.RelPath) tea.Cmd {
	request := domain.DiffRequest{Path: path, Staged: m.staged}

	m.request = request
	m.seqs.diff++

	return loadDiff(m.git, m.seqs.diff, request)
}

// branchesQuiet reloads the branch list after a poll without marking the panel as loading.
func (m *Model) branchesQuiet() tea.Cmd {
	m.seqs.branches++

	return loadBranches(m.git, m.seqs.branches)
}

func (m *Model) applyStatus(msg statusLoadedMsg) {
	if msg.seq != m.seqs.status {
		return // a late answer of a refresh that is no longer relevant
	}

	m.loading.status = false
	m.errs.status = msg.err
	if msg.err == nil {
		m.status = msg.status
	}
	m.clamp(Changes)
}

func (m *Model) applyBranches(msg branchesLoadedMsg) {
	if msg.seq != m.seqs.branches {
		return
	}

	m.loading.branches = false
	m.errs.branches = msg.err
	if msg.err == nil {
		m.branches = msg.branches
	}
	m.clamp(Branches)
}

func (m *Model) applyStashes(msg stashesLoadedMsg) {
	if msg.seq != m.seqs.stashes {
		return
	}

	m.loading.stashes = false
	m.errs.stashes = msg.err
	if msg.err == nil {
		m.stashes = msg.stashes
	}
	m.clamp(Stash)
}

func (m *Model) applyHistory(msg historyLoadedMsg) {
	if msg.seq != m.seqs.history {
		return
	}

	m.loading.history = false
	m.errs.history = msg.err
	if msg.err == nil {
		m.history = msg.page
	}
	m.clamp(History)
}

// applyCommitDetail stores one commit answer and re-renders its body at the current width.
func (m *Model) applyCommitDetail(msg commitDetailMsg) {
	if msg.seq != m.seqs.detail || !m.detail.open {
		return
	}

	m.detail.loading = false
	m.detail.err = msg.err
	if msg.err != nil {
		m.detail.loaded = false
		m.detail.data = domain.CommitDetail{}
		m.detail.body = []string{m.detailErrorRow()}
		m.detail.scroll = 0

		return
	}

	m.detail.loaded = true
	m.detail.data = msg.detail
	if msg.detail.Commit.Hash != "" {
		m.detail.commit = msg.detail.Commit
	}
	m.detail.body = m.renderDetailBody()
	m.clampDetailScroll()
}

func (m *Model) applyDiff(msg diffLoadedMsg) tea.Cmd {
	if msg.seq != m.seqs.diff {
		return nil
	}

	m.loading.diff = false
	m.errs.diff = msg.err
	m.request = msg.req

	// A reload that answers the same diff keeps the cursor and the marked hunks of the user, so the
	// poll never drops a selection while someone is staging by hunks.
	unchanged := msg.err == nil && m.loaded && m.diff.Equal(msg.diff)
	if !unchanged {
		m.diff = domain.Diff{}
		m.resetHunks()
	}
	if msg.err == nil {
		m.diff = msg.diff
	}

	sides := m.loadSides(m.diff) // resets the previous sides before the preview is rendered
	m.sync()
	m.clamp(Diff)

	return sides
}

// loadSides reads the real content of both sides of d through a command, never inline.
func (m *Model) loadSides(d domain.Diff) tea.Cmd {
	m.sides = diffSides{}
	m.seqs.sides++

	if m.files == nil || d.Binary || d.IsEmpty() {
		return nil
	}

	seq := m.seqs.sides
	oldPath, newPath := sidePaths(d)
	oldSrc, newSrc := sideSources(d.Staged)
	git, files := m.git, m.files

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), loadTimeout)
		defer cancel()

		old, oldErr := readSide(ctx, git, files, oldSrc, oldPath)
		content, newErr := readSide(ctx, git, files, newSrc, newPath)

		return sidesLoadedMsg{
			seq: seq, path: d.Path, staged: d.Staged,
			old: old, new: content, oldErr: oldErr, newErr: newErr,
		}
	}
}

// readSide reads one side from its git revision or from the worktree.
func readSide(ctx context.Context, git ports.GitService, files ports.FileService, src sideSource, path domain.RelPath) (domain.RevisionContent, error) {
	if src.worktree {
		if files == nil {
			return domain.RevisionContent{}, errNoService
		}

		content, err := files.ReadFile(ctx, path)
		if err != nil {
			return domain.RevisionContent{}, err
		}

		return domain.RevisionContent{Path: path, Text: content.Text, Truncated: content.Truncated}, nil
	}

	if git == nil {
		return domain.RevisionContent{}, errNoService
	}

	return git.FileAt(ctx, src.rev, path)
}

// applySides stores the loaded content, tolerating the sides that legitimately have none.
func (m *Model) applySides(msg sidesLoadedMsg) {
	if msg.seq != m.seqs.sides {
		return
	}
	if msg.path != m.request.Path || msg.staged != m.request.Staged {
		return
	}

	oldPath, newPath := sidePaths(m.diff)

	m.sides = diffSides{
		path:    msg.path,
		staged:  msg.staged,
		oldPath: oldPath,
		newPath: newPath,
		old:     msg.old.Text,
		new:     msg.new.Text,
		oldOK:   msg.oldErr == nil,
		newOK:   msg.newErr == nil,
		reason:  sidesReason(msg.oldErr, msg.newErr, msg.old, msg.new),
	}

	m.sync()
}

// writeTimeoutFor bounds one write; the operations that talk to a remote get a longer budget.
func writeTimeoutFor(op string) time.Duration {
	switch op {
	case opFetch, opPull, opPush:
		return networkTimeout
	default:
		return writeTimeout
	}
}

// writeCmd runs one write with its own timeout and reports the outcome to the panel.
func writeCmd(git ports.GitService, seq int, op string, run func(context.Context, ports.GitService) (string, error)) tea.Cmd {
	if git == nil {
		return func() tea.Msg { return writeDoneMsg{seq: seq, op: op, err: errNoService} }
	}

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), writeTimeoutFor(op))
		defer cancel()

		notice, err := run(ctx, git)

		return writeDoneMsg{seq: seq, op: op, notice: notice, err: err}
	}
}

func loadStatus(git ports.GitService, seq int) tea.Cmd {
	if git == nil {
		return func() tea.Msg { return statusLoadedMsg{seq: seq, err: errNoService} }
	}

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), loadTimeout)
		defer cancel()

		status, err := git.Status(ctx)

		return statusLoadedMsg{seq: seq, status: status, err: err}
	}
}

// pollStatus asks the port for the working tree on behalf of the poller; the epoch travels with the
// answer so a manual read that lands first is never overwritten.
func pollStatus(git ports.GitService, seq, epoch int) tea.Cmd {
	if git == nil {
		return func() tea.Msg { return pollStatusMsg{seq: seq, epoch: epoch, err: errNoService} }
	}

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), loadTimeout)
		defer cancel()

		status, err := git.Status(ctx)

		return pollStatusMsg{seq: seq, epoch: epoch, status: status, err: err}
	}
}

func loadBranches(git ports.GitService, seq int) tea.Cmd {
	if git == nil {
		return func() tea.Msg { return branchesLoadedMsg{seq: seq, err: errNoService} }
	}

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), loadTimeout)
		defer cancel()

		branches, err := git.Branches(ctx)

		return branchesLoadedMsg{seq: seq, branches: branches, err: err}
	}
}

func loadStashes(git ports.GitService, seq int) tea.Cmd {
	if git == nil {
		return func() tea.Msg { return stashesLoadedMsg{seq: seq, err: errNoService} }
	}

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), loadTimeout)
		defer cancel()

		stashes, err := git.Stashes(ctx)

		return stashesLoadedMsg{seq: seq, stashes: stashes, err: err}
	}
}

func loadHistory(git ports.GitService, seq, limit int) tea.Cmd {
	if git == nil {
		return func() tea.Msg { return historyLoadedMsg{seq: seq, err: errNoService} }
	}

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), loadTimeout)
		defer cancel()

		page, err := git.Commits(ctx, domain.CommitQuery{Limit: limit})

		return historyLoadedMsg{seq: seq, page: page, err: err}
	}
}

// loadDetail reads one commit with its message body and its per-file diffs.
func loadDetail(git ports.GitService, seq int, hash string) tea.Cmd {
	if git == nil {
		return func() tea.Msg { return commitDetailMsg{seq: seq, err: errNoService} }
	}

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), loadTimeout)
		defer cancel()

		detail, err := git.Show(ctx, hash)

		return commitDetailMsg{seq: seq, detail: detail, err: err}
	}
}

func loadDiff(git ports.GitService, seq int, request domain.DiffRequest) tea.Cmd {
	if git == nil {
		return func() tea.Msg { return diffLoadedMsg{seq: seq, req: request, err: errNoService} }
	}

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), loadTimeout)
		defer cancel()

		diff, err := git.Diff(ctx, request)

		return diffLoadedMsg{seq: seq, req: request, diff: diff, err: err}
	}
}
