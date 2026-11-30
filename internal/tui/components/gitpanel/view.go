package gitpanel

import (
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/MiguelFPP/tui-editor/internal/domain"
	"github.com/MiguelFPP/tui-editor/internal/tui/common"
	"github.com/MiguelFPP/tui-editor/internal/tui/keymap"
	"github.com/MiguelFPP/tui-editor/internal/tui/styles"
)

// tabGap separates the section labels; tabPad breathes inside each one. The mouse
// hit-testing relies on both.
const (
	tabGap = 2
	tabPad = 1
)

// titleSeparator joins the fields of the header row.
const titleSeparator = " · "

// helpColumn is the cell where the description of a documented shortcut starts.
const helpColumn = 20

// View composes the header, the section tabs and the body of the active section.
func (m Model) View() string {
	lines := make([]string, 0, m.bodyHeight()+headerRows+footerRows)

	lines = append(lines, m.headerLine())
	lines = append(lines, m.tabs())

	switch {
	case m.help:
		for _, line := range m.helpLines() {
			lines = append(lines, truncate(line, m.width))
		}
	case m.detail.open:
		lines = append(lines, m.detailLines()...)
		lines = append(lines, styles.MetaPlain.Render(truncate(m.detailFooterText(), m.width)))
	case m.confirm.open:
		lines = append(lines, m.confirmLines()...)
	case m.prompt.open:
		lines = append(lines, m.promptLines()...)
	case m.commit.open:
		lines = append(lines, m.commitLines()...)
	default:
		lines = append(lines, m.body()...)
		lines = append(lines, styles.MetaPlain.Render(truncate(m.footerText(), m.width)))
	}

	return strings.Join(lines, "\n")
}

// headerLine is the contextual bar: the panel identity and the state of the repository.
func (m Model) headerLine() string {
	left := " " + styles.SectionTitle.Render(truncate(m.titleText(), max(m.width-1, 0)))

	return padCells(left, m.width)
}

// Summary is the one-line counter the root status bar shows for the active section.
func (m Model) Summary() string {
	switch m.section {
	case Changes:
		summary := changeLabel(len(m.status.Files))
		if staged := len(m.status.Staged()); staged > 0 {
			label := " preparados"
			if staged == 1 {
				label = " preparado"
			}

			summary += " · " + strconv.Itoa(staged) + label
		}

		return "worktree · " + summary
	case Diff:
		return m.modeLabel() + " · " + strconv.Itoa(len(m.diff.Hunks)) + " hunks"
	case Branches:
		return strconv.Itoa(len(m.branches)) + " ramas"
	case Stash:
		return strconv.Itoa(len(m.stashes)) + " stashes"
	default:
		return strconv.Itoa(len(m.history.Commits)) + " commits"
	}
}

// titleText is the header of the panel: the repository identity, the state of the panel and the
// conflict banner, always in the same row.
func (m Model) titleText() string {
	parts := []string{"GIT"}
	if state := m.stateLabel(); state != "" {
		parts = append(parts, state) // the state goes first: a narrow panel must still show it
	}

	title := strings.Join(append(parts, m.identityLabels()...), titleSeparator)

	return title + m.conflictLabel(len(m.status.Conflicts()))
}

// identityLabels names the branch, its upstream and how far it is from it.
func (m Model) identityLabels() []string {
	switch {
	case m.status.Unborn:
		return []string{"rama " + m.status.Branch, "sin commits"}
	case m.status.Detached:
		return []string{"HEAD desacoplado", changeLabel(len(m.status.Files))}
	case m.status.Branch == "":
		return nil
	}

	parts := []string{"rama " + m.status.Branch}
	if m.status.Upstream != "" {
		parts = append(parts, m.status.Upstream)
	}
	if m.status.Ahead > 0 {
		parts = append(parts, "↑"+strconv.Itoa(m.status.Ahead))
	}
	if m.status.Behind > 0 {
		parts = append(parts, "↓"+strconv.Itoa(m.status.Behind))
	}

	return append(parts, changeLabel(len(m.status.Files)))
}

// stateLabel reports the operation in flight or the failure that stopped the panel; the actionable
// message stays in the body, the header only marks that something went wrong.
func (m Model) stateLabel() string {
	switch {
	case m.Err() != nil:
		return "error"
	case m.writing:
		return m.writeLabel()
	case m.loading.status:
		return "cargando…"
	default:
		return ""
	}
}

// writeLabel names the write in flight, also when the key that started it is unknown.
func (m Model) writeLabel() string {
	if m.writeOp == "" {
		return "escribiendo…"
	}

	return "escribiendo: " + m.writeOp
}

// conflictCount names the pending conflicts.
func conflictCount(count int) string {
	if count == 1 {
		return "1 conflicto"
	}

	return strconv.Itoa(count) + " conflictos"
}

// conflictLabel is the banner that documents the keys of a conflicted working tree.
func (m Model) conflictLabel(count int) string {
	if count == 0 {
		return ""
	}

	return titleSeparator + conflictCount(count) + titleSeparator +
		m.keys.Label(keymap.ActionGitResolve) + "/" + m.keys.Label(keymap.ActionGitResolveTheirs) + "/" +
		m.keys.Label(keymap.ActionGitAbortMerge)
}

func changeLabel(count int) string {
	switch count {
	case 0:
		return "sin cambios"
	case 1:
		return "1 cambio"
	default:
		return strconv.Itoa(count) + " cambios"
	}
}

func (m Model) tabs() string {
	cells := make([]string, 0, sectionCount)
	for section := Section(0); section < sectionCount; section++ {
		cells = append(cells, strings.Repeat(" ", tabPad)+section.String()+strings.Repeat(" ", tabPad))
	}

	// The plain text decides the cut: ANSI escapes must never reach the rune limit.
	joined := strings.Join(cells, strings.Repeat(" ", tabGap))
	if width := m.width; width > 0 && len([]rune(joined)) > width {
		return truncate(joined, width)
	}

	rendered := make([]string, 0, sectionCount)
	for index, cell := range cells {
		if Section(index) == m.section {
			rendered = append(rendered, styles.SubTabActive.Render(cell))

			continue
		}

		rendered = append(rendered, styles.SubTab.Render(cell))
	}

	return styles.SubBar.Render(" ") + strings.Join(rendered, styles.SubBar.Render(strings.Repeat(" ", tabGap)))
}

// body renders the visible window of the active section, in two columns when the layout splits.
func (m Model) body() []string {
	height := m.bodyHeight()

	// A failure of the panel or of the active section replaces the whole body, split included.
	if state, ok := m.failureLine(); ok {
		return pad([]string{state}, height)
	}

	if m.split {
		return m.splitBody(height)
	}

	if state, ok := m.stateLine(); ok {
		return pad([]string{state}, height)
	}

	rows := m.collapsedRows()
	start := m.offsets[m.section]
	if m.listCollapsed {
		start = m.scrollPreview
	}
	end := min(start+height, len(rows))

	window := make([]string, 0, height)
	for i := start; i < end; i++ {
		line := truncate(rows[i], m.width)
		if i == m.cursorRow() {
			line = styles.CursorPlain.Render(line)
		}

		window = append(window, line)
	}

	return pad(window, height)
}

// splitBody composes the list on the left and the diff preview on the right, separated by one
// divider. Every column keeps its own placeholder, so an empty diff never hides the file list.
func (m Model) splitBody(height int) []string {
	listW := m.listW
	previewW := max(m.width-listW-1, 0)

	left := fitRows(m.listPane(listW, height), listW, height)
	right := fitRows(m.previewPane(previewW, height), previewW, height)

	divider := styles.Divider
	glyph := "│"
	if m.dragging {
		divider = styles.DividerFocus
		glyph = "┃"
	}
	handle := divider.Render(glyph)

	out := make([]string, 0, height)
	for row := 0; row < height; row++ {
		out = append(out, left[row]+handle+right[row])
	}

	return out
}

// visibleCells counts the printable cells of a styled line.
func visibleCells(line string) int {
	count := 0
	inEscape := false

	for _, r := range line {
		switch {
		case r == 0x1b:
			inEscape = true
		case inEscape:
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}
		default:
			count++
		}
	}

	return count
}

// clipCells cuts a styled line to width visible cells, keeping the escapes.
func clipCells(line string, width int) string {
	if width <= 0 {
		return ""
	}

	var out strings.Builder
	visible := 0
	inEscape := false

	for _, r := range line {
		switch {
		case r == 0x1b:
			inEscape = true
			out.WriteRune(r)
		case inEscape:
			out.WriteRune(r)
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}
		case visible >= width:
			return out.String()
		default:
			out.WriteRune(r)
			visible++
		}
	}

	return out.String()
}

// tailCells returns a styled line from its n-th visible cell, keeping that cell's escapes.
func tailCells(line string, cells int) string {
	if cells <= 0 {
		return line
	}

	var pending strings.Builder
	visible := 0
	inEscape := false

	for i, r := range line {
		switch {
		case r == 0x1b:
			inEscape = true
			pending.WriteRune(r)
		case inEscape:
			pending.WriteRune(r)
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}
		case visible == cells:
			return pending.String() + line[i:]
		default:
			visible++
			pending.Reset()
		}
	}

	return ""
}

// listPane renders the left column: the stacked group headers and their scrollable files.
func (m Model) listPane(width, height int) []string {
	rows := m.column(m.listPlaceholder(), m.scrollList, m.cursors[Changes], width, height)
	if cursor := m.cursors[Changes] - m.scrollList; cursor >= 0 && cursor < len(rows) {
		rows[cursor] = styles.SelectionMarker.Render("▏") + clipCells(rows[cursor], max(width-1, 0))
	}

	return rows
}

// previewPane renders the right column; its first row names the diff and scrolls with it.
func (m Model) previewPane(width, height int) []string {
	return m.column(m.previewPlaceholder(), m.scrollPreview, m.hunkCursorRow(), width, height)
}

// frameColumn draws a rounded frame around content, exactly width by height cells.
func frameColumn(content []string, width, height int) []string {
	if width <= 2*frameSide || height <= 2*frameSide {
		return fitRows(content, width, height)
	}

	lines := fitRows(content, innerCells(width), innerCells(height))
	box := styles.Border.Render(strings.Join(lines, "\n"))

	return strings.Split(box, "\n")
}

// fitRows clips every row to width cells and pads the slice to exactly height rows.
func fitRows(rows []string, width, height int) []string {
	out := make([]string, 0, max(height, 0))
	for row := 0; row < height; row++ {
		line := ""
		if row < len(rows) {
			line = rows[row]
		}

		out = append(out, padCells(line, width))
	}

	return out
}

// listPlaceholder returns the left rows, or the message of an empty or loading section.
func (m Model) listPlaceholder() []string {
	if rows := m.listRows(); len(rows) > 0 {
		return rows
	}

	switch m.section {
	case Changes:
		if m.loading.status {
			return []string{styles.MetaPlain.Render("cargando…")}
		}
		if m.status.Unborn {
			return []string{styles.MetaPlain.Render("sin commits todavía")}
		}

		return []string{styles.MetaPlain.Render("sin cambios")}
	default:
		return []string{styles.MetaPlain.Render("cargando…")}
	}
}

// previewPlaceholder returns the right rows, or the message shown before a diff is loaded.
func (m Model) previewPlaceholder() []string {
	if rows := m.previewRows(); len(rows) > 0 {
		return rows
	}

	return []string{styles.MetaPlain.Render("sin diff · enter en Cambios para cargarlo")}
}

// column renders one column of the split body: truncate, highlight the cursor row and pad.
func (m Model) column(rows []string, offset, cursor, width, height int) []string {
	out := make([]string, 0, height)
	for row := 0; row < height; row++ {
		index := offset + row

		line := ""
		if index >= 0 && index < len(rows) {
			line = truncate(rows[index], width)
			if index == cursor {
				line = styles.CursorPlain.Render(line)
			}
		}

		out = append(out, padCells(line, width))
	}

	return out
}

// cursorRow is the highlighted row of the single column: the hunk cursor of a collapsed preview,
// or the cursor of the active section.
func (m Model) cursorRow() int {
	if m.listCollapsed && (m.section == Diff || m.loaded) {
		return m.hunkCursorRow()
	}

	return m.cursors[m.section]
}

// hunkCursorRow is the row of the preview that starts the hunk under the cursor; the section header
// occupies the first row.
func (m Model) hunkCursorRow() int {
	if m.hunkCursor < 0 || m.hunkCursor >= len(m.hunkRows) {
		return -1
	}

	return m.hunkRows[m.hunkCursor].start
}

// padCells clips line to width cells and fills the rest with spaces.
func padCells(line string, width int) string {
	if width <= 0 {
		return ""
	}

	line = truncate(line, width)
	if gap := width - lipgloss.Width(line); gap > 0 {
		return line + strings.Repeat(" ", gap)
	}

	return line
}

// failureLine is the failure of the panel or of the active section; it replaces the whole body.
func (m Model) failureLine() (string, bool) {
	if m.writeErr != nil {
		return styles.FailPlain.Render(truncate("error al escribir: "+describeError(m.writeErr), m.width)), true
	}
	if err := m.sectionError(m.section); err != nil {
		return styles.FailPlain.Render(truncate("error: "+describeError(err), m.width)), true
	}

	return "", false
}

// stateLine is the message that replaces the rows while loading or when there is nothing to show.
func (m Model) stateLine() (string, bool) {
	if state, ok := m.failureLine(); ok {
		return state, true
	}
	if m.sectionLoading(m.section) && len(m.active()) == 0 {
		return styles.MetaPlain.Render("cargando…"), true
	}

	switch m.section {
	case Changes:
		switch {
		case m.status.Unborn:
			return styles.MetaPlain.Render(truncate("sin commits todavía", m.width)), true
		case len(m.status.Files) == 0:
			return styles.MetaPlain.Render(truncate("sin cambios", m.width)), true
		}
	case Diff:
		if !m.loaded {
			return styles.MetaPlain.Render(truncate("sin diff · enter en Cambios para cargarlo", m.width)), true
		}
	case Branches:
		if len(m.branches) == 0 {
			return styles.MetaPlain.Render(truncate("sin ramas", m.width)), true
		}
	case Stash:
		if len(m.stashes) == 0 {
			return styles.MetaPlain.Render(truncate("sin stash · z en Cambios para guardar cambios", m.width)), true
		}
	case History:
		if len(m.history.Commits) == 0 {
			return styles.MetaPlain.Render(truncate("sin commits", m.width)), true
		}
	}

	return "", false
}

func (m Model) footerText() string {
	parts := make([]string, 0, 6)
	if m.notice != "" {
		parts = append(parts, m.notice)
	}
	parts = append(parts, m.keys.Label(keymap.ActionGitSectionNext)+": sección")

	switch m.section {
	case Changes:
		parts = append(parts, "worktree", changeLabel(len(m.status.Files)))
		if staged := len(m.status.Staged()); staged > 0 {
			label := " preparados"
			if staged == 1 {
				label = " preparado"
			}

			parts = append(parts, strconv.Itoa(staged)+label)
		}
		if conflicts := len(m.status.Conflicts()); conflicts > 0 {
			parts = append(parts, conflictCount(conflicts))
		}
		parts = append(parts,
			m.keys.Label(keymap.ActionGitStage)+": preparar",
			m.keys.Label(keymap.ActionGitUnstage)+": quitar",
			m.keys.Label(keymap.ActionGitCommit)+": commit",
			m.keys.Label(keymap.ActionGitStash)+": stash",
			m.keys.Label(keymap.ActionGitLayoutToggle)+": columnas",
			m.keys.Label(keymap.ActionGitToggleList)+": lista",
		)
		if len(m.status.Conflicts()) > 0 {
			parts = append(parts,
				m.keys.Label(keymap.ActionGitResolve)+"/"+m.keys.Label(keymap.ActionGitResolveTheirs)+": resolver",
				m.keys.Label(keymap.ActionGitAbortMerge)+": abortar merge",
			)
		}
	case Diff:
		parts = append(parts, m.modeLabel())
		if hunk := m.hunkLabel(); hunk != "" {
			parts = append(parts, hunk)
		}
		parts = append(parts, m.layout.String(),
			m.keys.Label(keymap.ActionGitHunkToggle)+": marcar",
			m.keys.Label(keymap.ActionGitDiff)+": "+m.modeLabel(),
			m.keys.Label(keymap.ActionGitLayoutToggle)+": columnas",
		)
		if m.staged {
			parts = append(parts, m.keys.Label(keymap.ActionGitUnstage)+": quitar hunks")
		} else if m.loaded {
			parts = append(parts, m.keys.Label(keymap.ActionGitStage)+": preparar hunks")
		}
	case Branches:
		parts = append(parts, strconv.Itoa(len(m.branches))+" ramas",
			m.keys.Label(keymap.ActionGitActivate)+": checkout",
			m.keys.Label(keymap.ActionGitNewBranch)+": nueva",
			m.keys.Label(keymap.ActionGitDeleteBranch)+": borrar",
			m.keys.Label(keymap.ActionGitMerge)+": merge",
		)
	case Stash:
		parts = append(parts, strconv.Itoa(len(m.stashes))+" stashes",
			m.keys.Label(keymap.ActionGitActivate)+": aplicar",
			m.keys.Label(keymap.ActionGitStash)+": pop",
			m.keys.Label(keymap.ActionGitDeleteBranch)+": descartar",
		)
	case History:
		parts = append(parts, strconv.Itoa(len(m.history.Commits))+" commits",
			m.keys.Label(keymap.ActionGitActivate)+": detalle",
		)
	}

	switch {
	case m.section == Diff && m.diff.Truncated:
		parts = append(parts, "diff truncado")
	case m.section == History && m.history.Truncated:
		parts = append(parts, "historial truncado")
	case m.section == Stash && len(m.stashes) >= domain.MaxStashes:
		parts = append(parts, "lista truncada")
	case m.section == Changes && m.status.Truncated:
		parts = append(parts, "lista truncada")
	}

	return strings.Join(parts, " · ")
}

// detailFooterText names the keys of the commit detail and what it contains.
func (m Model) detailFooterText() string {
	additions, deletions := m.detail.data.Totals()
	parts := []string{
		m.keys.Label(keymap.ActionGitBack) + " vuelve",
		m.keys.Label(keymap.ActionGitUp) + ", " + m.keys.Label(keymap.ActionGitDown) + " scroll",
		detailTotals(len(m.detail.data.Files), additions, deletions),
	}
	if m.detail.data.Truncated {
		parts = append(parts, "detalle truncado")
	}

	return strings.Join(parts, " · ")
}

// detailLines is the visible window of the commit detail: loading, failure or the cached body.
func (m Model) detailLines() []string {
	height := m.bodyHeight()
	rows := m.detail.body

	switch {
	case m.detail.loading:
		rows = []string{m.detailLoadingRow()}
	case m.detail.err != nil:
		rows = []string{m.detailErrorRow()}
	}

	start := m.clampOffset(m.detail.scroll, len(rows), height)
	end := min(start+height, len(rows))

	window := make([]string, 0, height)
	for i := start; i < end; i++ {
		window = append(window, truncate(rows[i], m.width))
	}

	return pad(window, height)
}

// detailLoadingRow is the row shown while the commit detail is read.
func (m Model) detailLoadingRow() string {
	return styles.MetaPlain.Render("cargando commit…")
}

// detailErrorRow is the row shown when the commit detail cannot be read.
func (m Model) detailErrorRow() string {
	return styles.FailPlain.Render(truncate("error: "+describeError(m.detail.err), m.width))
}

// renderDetailBody renders the commit header, its message body and every file diff.
func (m Model) renderDetailBody() []string {
	commit := m.detail.commit
	short := commit.ShortHash
	if short == "" {
		short = truncateHash(commit.Hash)
	}

	header := "commit " + short
	if commit.Author != "" {
		header += " · " + commit.Author
	}
	if !commit.Date.IsZero() {
		header += " · " + commit.Date.Format("2006-01-02 15:04")
	}

	lines := []string{styles.SectionTitle.Render(truncate(header, m.width))}
	if commit.Subject != "" {
		lines = append(lines, truncate(commit.Subject, m.width))
	}

	if body := strings.TrimRight(m.detail.data.Body, "\n"); body != "" {
		lines = append(lines, "")
		for _, line := range strings.Split(body, "\n") {
			lines = append(lines, truncate(line, m.width))
		}
	}

	additions, deletions := m.detail.data.Totals()
	lines = append(lines, "")
	lines = append(lines,
		styles.MetaPlain.Render(truncate(detailTotals(len(m.detail.data.Files), additions, deletions), m.width)))

	if len(m.detail.data.Files) == 0 {
		lines = append(lines, styles.MetaPlain.Render(truncate("sin archivos", m.width)))

		return lines
	}

	for _, file := range m.detail.data.Files {
		lines = append(lines, styles.SectionTitle.Render(truncate(detailFileHeader(file), m.width)))
		if rendered := common.RenderDiff(file, m.width, true); rendered != "" {
			lines = append(lines, strings.Split(rendered, "\n")...)
		}
	}

	if m.detail.data.Truncated {
		lines = append(lines, styles.MetaPlain.Render(truncate("detalle truncado", m.width)))
	}

	return lines
}

// detailTotals summarizes the files of a commit and their line changes.
func detailTotals(files, additions, deletions int) string {
	label := strconv.Itoa(files) + " archivos"
	if files == 1 {
		label = "1 archivo"
	}

	return label + " · +" + strconv.Itoa(additions) + " -" + strconv.Itoa(deletions)
}

// detailFileHeader names one file of the commit with its own line changes.
func detailFileHeader(file domain.Diff) string {
	path := display(file.Path)
	if !file.OrigPath.IsZero() && file.OrigPath != file.Path {
		path = display(file.OrigPath) + " → " + path
	}

	label := path + " · +" + strconv.Itoa(file.Additions) + " -" + strconv.Itoa(file.Deletions)
	if file.Binary {
		label += " · binario"
	}

	return label
}

func (m Model) modeLabel() string {
	if m.staged {
		return "staged"
	}

	return "worktree"
}

// helpLines documents the panel by section, plus the keys every modal owns.
func (m Model) helpLines() []string {
	lines := []string{
		"ayuda · panel de git",
		"",
		" general",
		helpRow(m.keys.Label(keymap.ActionGitSectionNext)+" / "+m.keys.Label(keymap.ActionGitSectionPrev),
			"cambiar de sección (también con clic en la pestaña)"),
		helpRow(m.keys.Label(keymap.ActionGitUp)+", "+m.keys.Label(keymap.ActionGitDown),
			"mover el cursor; la rueda desplaza la lista"),
		helpRow(m.keys.Label(keymap.ActionGitRefresh),
			"refrescar estado, ramas, stash e historial"),
		helpRow(m.keys.Label(keymap.ActionGitLayoutToggle),
			"alternar una o dos columnas en Cambios y Diff"),
		helpRow(m.keys.Label(keymap.ActionGitWidthShrink)+" / "+m.keys.Label(keymap.ActionGitWidthGrow),
			"reducir o ampliar la lista (también arrastrando el borde)"),
		helpRow(m.keys.Label(keymap.ActionGitToggleList),
			"minimizar la lista y dejar el diff a todo el ancho"),
		helpRow(m.keys.Label(keymap.ActionGitFetch)+" / "+m.keys.Label(keymap.ActionGitPull)+" / "+m.keys.Label(keymap.ActionGitPush),
			"fetch, pull y push"),
		helpRow(m.keys.Label(keymap.ActionGitBack),
			"cerrar la ayuda o volver a Cambios"),
		helpRow(m.keys.Label(keymap.ActionGitHelp),
			"mostrar u ocultar esta ayuda"),
		"",
	}
	lines = append(lines, m.helpSection(Changes,
		helpRow(m.keys.Label(keymap.ActionGitActivate), "cargar el diff del archivo"),
		helpRow(m.keys.Label(keymap.ActionGitStage)+" / "+m.keys.Label(keymap.ActionGitUnstage), "preparar el archivo o quitar el archivo seleccionado"),
		helpRow(m.keys.Label(keymap.ActionGitCommit), "abrir el editor del mensaje del commit"),
		helpRow(m.keys.Label(keymap.ActionGitStash), "guardar los cambios en el stash"),
		helpRow(m.keys.Label(keymap.ActionGitResolve)+" / "+m.keys.Label(keymap.ActionGitResolveTheirs), "resolver el conflicto con ours o con theirs"),
		helpRow(m.keys.Label(keymap.ActionGitAbortMerge), "abortar el merge en curso"),
	)...)
	lines = append(lines, m.helpSection(Diff,
		helpRow(m.keys.Label(keymap.ActionGitDiff), "alternar entre worktree y staged"),
		helpRow(m.keys.Label(keymap.ActionGitHunkPrev)+" / "+m.keys.Label(keymap.ActionGitHunkNext), "mover el cursor entre hunks"),
		helpRow(m.keys.Label(keymap.ActionGitHunkToggle), "marcar o desmarcar el hunk"),
		helpRow(m.keys.Label(keymap.ActionGitStage)+" / "+m.keys.Label(keymap.ActionGitUnstage), "preparar o quitar los hunks marcados"),
	)...)
	lines = append(lines, m.helpSection(Branches,
		helpRow(m.keys.Label(keymap.ActionGitActivate), "checkout de la rama seleccionada"),
		helpRow(m.keys.Label(keymap.ActionGitNewBranch), "crear una rama: nombre y punto de partida opcional"),
		helpRow(m.keys.Label(keymap.ActionGitDeleteBranch), "borrar la rama seleccionada"),
		helpRow(m.keys.Label(keymap.ActionGitMerge), "fusionar la rama seleccionada en la actual"),
	)...)
	lines = append(lines, m.helpSection(Stash,
		helpRow(m.keys.Label(keymap.ActionGitActivate), "aplicar la entrada seleccionada"),
		helpRow(m.keys.Label(keymap.ActionGitStash), "pop de la entrada seleccionada"),
		helpRow(m.keys.Label(keymap.ActionGitDeleteBranch), "descartar la entrada seleccionada"),
	)...)
	lines = append(lines, m.helpSection(History,
		helpRow(m.keys.Label(keymap.ActionGitUp)+", "+m.keys.Label(keymap.ActionGitDown), "recorrer los commits (solo lectura)"),
		helpRow(m.keys.Label(keymap.ActionGitActivate), "abrir el detalle del commit"),
	)...)

	return append(lines,
		"",
		" modales",
		"  commit: "+m.keys.Label(keymap.ActionGitCommitSave)+" confirma, "+
			m.keys.Label(keymap.ActionGitCommitCancel)+" cancela, enter añade una línea",
		"  prompt y confirmación: "+m.keys.Label(keymap.ActionGitPromptConfirm)+" confirma, "+
			m.keys.Label(keymap.ActionGitPromptCancel)+" cancela",
		"  confirmar un borrado: "+m.keys.Label(keymap.ActionGitConfirmYes)+" confirma, "+
			m.keys.Label(keymap.ActionGitConfirmNo)+" cancela",
	)
}

// helpRow renders one documented shortcut: the keys of its actions, aligned, and its description.
func helpRow(keys, desc string) string {
	return "  " + keys + strings.Repeat(" ", max(helpColumn-len([]rune(keys)), 3)) + desc
}

// helpSection renders the heading of one section plus its keys; the active one is marked.
func (m Model) helpSection(section Section, keys ...string) []string {
	heading := " " + section.String()
	if section == m.section {
		heading += " · sección actual"
	}

	return append([]string{heading}, append(keys, "")...)
}

// commitLines renders the commit editor over the whole body of the panel.
func (m Model) commitLines() []string {
	lines := make([]string, 0, m.bodyHeight()+footerRows)
	if m.writing {
		lines = append(lines, styles.ModalHint.Render("escribiendo el commit…"))
	}
	if m.commit.err != nil {
		lines = append(lines, styles.FailPlain.Render("error: "+describeError(m.commit.err)))
	}
	lines = append(lines, strings.Split(m.commit.area.View(), "\n")...)

	hints := m.keys.Label(keymap.ActionGitCommitSave) + " confirma · " +
		m.keys.Label(keymap.ActionGitCommitCancel) + " cancela · enter nueva línea"

	return m.modal("COMMIT", lines, hints)
}

// promptLines renders the one-line prompt over the whole body of the panel.
func (m Model) promptLines() []string {
	lines := make([]string, 0, m.bodyHeight()+footerRows)
	lines = append(lines, m.prompt.input.View())

	if m.writing {
		lines = append(lines, styles.ModalHint.Render("escribiendo…"))
	}
	if m.prompt.err != nil {
		lines = append(lines, styles.FailPlain.Render("error: "+describeError(m.prompt.err)))
	}

	hints := m.keys.Label(keymap.ActionGitPromptConfirm) + " confirma · " +
		m.keys.Label(keymap.ActionGitPromptCancel) + " cancela"

	return m.modal(strings.ToUpper(m.promptTitle()), lines, hints)
}

func (m Model) promptTitle() string {
	if m.prompt.kind == promptStashMessage {
		return "stash · mensaje (opcional)"
	}

	return "rama nueva · nombre [punto de partida]"
}

// confirmLines renders the confirmation over the whole body of the panel.
func (m Model) confirmLines() []string {
	lines := make([]string, 0, m.bodyHeight()+footerRows)
	lines = append(lines, styles.ModalHint.Render(m.confirmQuestion()))

	if m.writing {
		lines = append(lines, styles.ModalHint.Render("escribiendo…"))
	}
	if m.confirm.err != nil {
		lines = append(lines, styles.FailPlain.Render("error: "+describeError(m.confirm.err)))
	}

	hints := m.keys.Label(keymap.ActionGitConfirmYes) + " confirma · " +
		m.keys.Label(keymap.ActionGitConfirmNo) + " cancela"

	return m.modal("CONFIRMAR", lines, hints)
}

// modal floats a rounded box over the body of the panel, the only place where the
// design allows a full frame.
func (m Model) modal(title string, body []string, hints string) []string {
	height := m.bodyHeight() + footerRows
	width := m.width

	inner := max(min(width-10, 60), 8)
	// The textarea renders more rows than its logical height; cap the body so the
	// hints always fit inside the canvas.
	if limit := max(height-6, 1); len(body) > limit {
		body = body[:limit]
	}

	content := make([]string, 0, len(body)+2)
	content = append(content, styles.ModalTitle.Render(truncate(title, inner)))
	for _, line := range body {
		content = append(content, truncate(line, inner))
	}
	content = append(content, styles.ModalHint.Render(truncate(hints, inner)))

	box := styles.Modal.Render(strings.Join(content, "\n"))
	boxLines := strings.Split(box, "\n")
	boxWidth := lipgloss.Width(box)

	canvas := make([]string, 0, height)
	for row := 0; row < height; row++ {
		canvas = append(canvas, strings.Repeat(" ", width))
	}

	left := max((width-boxWidth)/2, 0)
	top := max((height-len(boxLines))/2, 0)
	for index, line := range boxLines {
		row := top + index
		if row < 0 || row >= len(canvas) {
			continue
		}

		canvas[row] = padCells(strings.Repeat(" ", left)+line, width)
	}

	return canvas
}

// confirmQuestion describes what the pending confirmation would do.
func (m Model) confirmQuestion() string {
	switch m.confirm.kind {
	case confirmDeleteBranch:
		return "¿borrar la rama " + m.confirm.branch + "?"
	case confirmStashDrop:
		return "¿descartar stash@{" + strconv.Itoa(m.confirm.index) + "}?"
	case confirmAbortMerge:
		return "¿abortar el merge en curso?"
	default:
		return ""
	}
}

// pad fills the body up to the available height, so the layout stays stable.
func pad(lines []string, height int) []string {
	for len(lines) < height {
		lines = append(lines, "")
	}

	return lines
}
