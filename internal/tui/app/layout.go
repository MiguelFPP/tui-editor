package app

import (
	"fmt"
	"image"
	"sort"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/MiguelFPP/tui-editor/internal/tui/keymap"
	"github.com/MiguelFPP/tui-editor/internal/tui/styles"
)

// toastPrefix marks the statusbar toast, distinct from the panel error lines.
const toastPrefix = "aviso: "

// tabGap separates the numbered tabs; tabPad breathes inside the active block.
const (
	tabGap = 2
	tabPad = 1
)

// borderSide is the chrome one panel box spends on each of its four sides. The
// base panels no longer draw a frame, but overlays and tests still use it.
const borderSide = 1

// helpPadding is the horizontal padding styles.Help adds on each side.
const helpPadding = 2

// overlayBoxChrome is the cells the shared overlay box spends: a frame plus the
// padding on both sides. Long lines are clipped to what is left of the canvas.
const overlayBoxChrome = 2 * (borderSide + helpPadding)

// resize recomputes the canvas and the panel rectangles; the root owns hit-testing.
func (m *Model) resize() {
	width, height := m.canvas()
	body := bodyHeight(height)
	treeW := m.treeWidthNow(width)
	editorX, editorW := 0, width
	if treeW > 0 {
		editorX = treeW + borderSide
		editorW = max(width-editorX, 0)
	}

	// A collapsed tree leaves no rectangle at all, so its clicks reach the editor.
	treeRect := image.Rectangle{}
	if treeW > 0 {
		treeRect = image.Rect(0, headerRows, treeW, headerRows+body)
	}

	// The hidden tree keeps the geometry of its visible form: its cursor must not be clamped.
	treeArea := treeRect
	if treeW == 0 {
		hiddenW := splitWidth(width, m.treeWidth)
		treeArea = image.Rect(0, headerRows, hiddenW, headerRows+body)
	}

	editorRect := image.Rect(editorX, headerRows, editorX+editorW, headerRows+body)
	panelInner := image.Rect(0, headerRows, width, headerRows+body)

	m.tree.SetBounds(treeArea.Min.X, treeArea.Min.Y, treeArea.Dx(), treeArea.Dy())
	if m.hasEditor {
		m.editor.SetSize(editorRect.Dx(), editorRect.Dy())
	}
	m.git.SetBounds(panelInner.Min.X, panelInner.Min.Y, panelInner.Dx(), panelInner.Dy())
	m.docker.SetBounds(panelInner.Min.X, panelInner.Min.Y, panelInner.Dx(), panelInner.Dy())

	m.treeRect, m.editorRect = treeRect, editorRect
	m.gitRect, m.dockerRect = panelInner, panelInner
	m.splitterRect = m.splitterBounds(treeW, body)
	m.collapseRect = m.collapseBounds(width)
	m.markTabs(width)
}

// splitterBounds is the one shared divider cell of the tree and the editor, or an empty rectangle.
func (m Model) splitterBounds(treeW, body int) image.Rectangle {
	if !m.canSplit() {
		return image.Rectangle{}
	}

	return image.Rect(treeW, headerRows, treeW+borderSide, headerRows+body)
}

// collapseBounds is the right-aligned tree button of the tab row, or empty when it does not fit.
func (m Model) collapseBounds(width int) image.Rectangle {
	if m.tab != FilesTab {
		return image.Rectangle{}
	}

	size := lipgloss.Width(m.collapseLabel())
	start := width - lipgloss.Width(m.controlsLabel())
	if start >= m.tabLabelsWidth() {
		return image.Rect(start, headerRows-1, start+size, headerRows)
	}

	return image.Rectangle{}
}

// collapseLabel is the tree button: it points left while the tree is shown and right while hidden.
func (m Model) collapseLabel() string {
	if m.treeCollapsed {
		return "[>]"
	}

	return "[<]"
}

// controlsLabel is the right-aligned group of the tab row.
func (m Model) controlsLabel() string {
	return styles.TabControl.Render(m.collapseLabel()+" árbol  ") +
		styles.HintKey.Render(m.keys.Label(keymap.ActionHelp)) + styles.TabControl.Render("  ") +
		styles.HintKey.Render(m.keys.Label(keymap.ActionConfig))
}

// tabTitle is the numbered label of one tab.
func tabTitle(tab Tab) string {
	return fmt.Sprintf("%d %s", int(tab)+1, tab.String())
}

// tabCell is the full block of one tab, padding included; the active background covers it.
func tabCell(tab Tab) string {
	return strings.Repeat(" ", tabPad) + tabTitle(tab) + strings.Repeat(" ", tabPad)
}

// tabLabelsWidth is the rendered width of the numbered tabs and their gaps.
func (m Model) tabLabelsWidth() int {
	total := 0
	for tab := Tab(0); tab < tabCount; tab++ {
		if tab > 0 {
			total += tabGap
		}
		total += lipgloss.Width(tabCell(tab))
	}

	return total
}

// markTabs stores the rectangle of every top tab, on the row between the title and the body.
func (m *Model) markTabs(width int) {
	m.tabRects = [tabCount]image.Rectangle{}

	column := 0
	for tab := Tab(0); tab < tabCount; tab++ {
		size := lipgloss.Width(tabCell(tab))
		if column+size > width {
			return // the labels a narrow row cannot show are not clickable
		}

		m.tabRects[tab] = image.Rect(column, headerRows-1, column+size, headerRows)
		column += size + tabGap
	}
}

func (m Model) canvas() (int, int) {
	return max(m.width, minWidth), max(m.height, minHeight)
}

func bodyHeight(height int) int {
	return max(height-headerRows-footerRows, 0)
}

// splitWidth reserves the left column for the tree: the explicit width when given, a percentage
// otherwise, always capped so the editor keeps a minimum.
func splitWidth(total, explicit int) int {
	reserve := explicit
	if reserve == 0 {
		reserve = total * treePercent / 100
	}

	tree := clamp(reserve, minTree, max(total-minEditorBox, minTree))

	return clamp(tree, 0, total)
}

// render composes the header, the active tab and the statusbar.
func (m Model) render() string {
	width, height := m.canvas()

	lines := make([]string, 0, height)
	lines = append(lines, m.titleLine(width))
	lines = append(lines, m.tabsLine(width))
	lines = append(lines, m.body(width, height)...)
	lines = append(lines, m.statusLine(width))

	content := strings.Join(lines, "\n")
	switch {
	case m.help:
		content = m.helpOverlay(content, width, height)
	case m.configOpen:
		content = m.configOverlay(content, width, height)
	}

	return m.overlayToast(content, width, height)
}

// titleLine is the top bar: the project identity centered and the version on the right.
func (m Model) titleLine(width int) string {
	title := "tui-editor — " + m.repoLabel()
	version := ""
	if value := strings.TrimSpace(m.version); value != "" {
		version = "v" + strings.TrimPrefix(value, "v")
	}

	versionW := lipgloss.Width(version)
	available := width
	if versionW > 0 {
		available = max(width-versionW-2, 0)
	}
	if lipgloss.Width(title) > available {
		title = clipCells(title, available)
	}

	start := max((available-lipgloss.Width(title))/2, 0)
	line := headerPad(start) + styles.TitleText.Render(title)
	used := start + lipgloss.Width(title)
	if versionW == 0 {
		return line + headerPad(max(width-used, 0))
	}

	versionStart := max(width-versionW-1, used+1)
	line += headerPad(max(versionStart-used, 0)) + styles.VersionText.Render(version)
	used = versionStart + versionW

	return line + headerPad(max(width-used, 0))
}

// body renders the panels of the active tab, always exactly bodyHeight rows high.
func (m Model) body(width, height int) []string {
	rows := bodyHeight(height)

	switch m.tab {
	case GitTab:
		return fitBox(m.git.View(), width, rows)
	case DockerTab:
		return fitBox(m.docker.View(), width, rows)
	}

	treeW := m.treeWidthNow(width)
	if treeW == 0 {
		return fitBox(m.editorBox(width, rows), width, rows) // a collapsed tree leaves the whole width
	}

	editorW := max(width-treeW-borderSide, 0)
	treeLines := fitBox(m.tree.View(), treeW, rows)
	editorLines := fitBox(m.editorBox(editorW, rows), editorW, rows)

	divider := styles.Divider
	if m.focus == FocusTree || m.dragging {
		divider = styles.DividerFocus
	}

	out := make([]string, 0, rows)
	for i := range treeLines {
		out = append(out, treeLines[i]+divider.Render("│")+editorLines[i])
	}

	if m.dragging {
		out = m.paintSplitter(out, treeW)
	}

	return out
}

// editorBox renders the preview, or the placeholder before a file is chosen.
func (m Model) editorBox(width, height int) string {
	if m.hasEditor {
		return m.editor.View()
	}

	return lipgloss.Place(max(width, 1), max(height, 1), lipgloss.Center, lipgloss.Center,
		styles.Placeholder.Render("selecciona un archivo"))
}

// tabsLine renders the numbered tabs on the left and the global controls on the right.
func (m Model) tabsLine(width int) string {
	left := m.tabLabelsLine()
	right := m.controlsLabel()

	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		return padLine(left, width)
	}

	return left + headerPad(gap) + right
}

// tabLabelsLine renders the numbered tabs with their gaps.
func (m Model) tabLabelsLine() string {
	parts := make([]string, 0, tabCount*2-1)

	for tab := Tab(0); tab < tabCount; tab++ {
		if tab > 0 {
			parts = append(parts, headerPad(tabGap))
		}

		style := styles.Tab
		if tab == m.tab {
			style = styles.TabActive
		}

		parts = append(parts, style.Render(tabCell(tab)))
	}

	return strings.Join(parts, "")
}

// statusLine shows the active module, its counters and the contextual shortcuts.
func (m Model) statusLine(width int) string {
	left := styles.StatusModule.Render(" "+m.tab.String()) +
		styles.StatusText.Render(" · "+m.statusSummary())
	if m.loading() {
		left = m.spinner.View() + " " + left
	}

	right := m.statusHints()
	gap := width - lipgloss.Width(left) - lipgloss.Width(right) - 1
	if gap < 0 {
		right = ""
		gap = width - lipgloss.Width(left) - 1
	}

	line := left
	if gap > 0 {
		line += styles.StatusBar.Render(strings.Repeat(" ", gap))
	}
	line += right + styles.StatusBar.Render(" ")

	return padLine(line, width)
}

// statusSummary is the muted counter group of the active tab.
func (m Model) statusSummary() string {
	switch m.tab {
	case GitTab:
		return m.git.Summary() + " · foco: " + m.focusLabel()
	case DockerTab:
		return m.docker.Summary() + " · foco: " + m.focusLabel()
	default:
		return m.tree.Summary() + " · foco: " + m.focusLabel()
	}
}

// statusHints lists the shortcuts that matter in the active tab.
func (m Model) statusHints() string {
	var actions []struct {
		action keymap.Action
		label  string
	}

	switch m.tab {
	case GitTab:
		actions = []struct {
			action keymap.Action
			label  string
		}{
			{keymap.ActionGitStage, "preparar"},
			{keymap.ActionGitCommit, "commit"},
			{keymap.ActionGitFetch, "fetch"},
			{keymap.ActionGitPull, "pull"},
			{keymap.ActionGitPush, "push"},
		}
	case DockerTab:
		actions = []struct {
			action keymap.Action
			label  string
		}{
			{keymap.ActionDockerLogs, "logs"},
			{keymap.ActionDockerStats, "stats"},
			{keymap.ActionDockerStart, "start"},
			{keymap.ActionDockerStop, "stop"},
			{keymap.ActionDockerRestart, "restart"},
		}
	default:
		actions = []struct {
			action keymap.Action
			label  string
		}{
			{keymap.ActionTreeActivate, "abrir"},
			{keymap.ActionEditorEdit, "editar"},
			{keymap.ActionEditorExternal, "externo"},
			{keymap.ActionQuit, "salir"},
		}
	}

	parts := make([]string, 0, len(actions))
	for _, entry := range actions {
		parts = append(parts, styles.HintKey.Render(m.keys.Label(entry.action))+
			styles.StatusText.Render(" "+entry.label))
	}

	return strings.Join(parts, styles.StatusText.Render(" · "))
}

// headerPad paints n cells of the header background.
func headerPad(cells int) string {
	if cells <= 0 {
		return ""
	}

	return styles.TabBar.Render(strings.Repeat(" ", cells))
}

// helpOverlay centers the help box over the layout without changing its size.
func (m Model) helpOverlay(base string, width, height int) string {
	box := styles.Help.Render(strings.Join(helpLines(m.keys), "\n"))

	return overlayBox(base, box, width, height)
}

// configOverlay centers the read-only configuration box over the layout.
func (m Model) configOverlay(base string, width, height int) string {
	box := styles.Help.Render(strings.Join(m.configLines(width), "\n"))

	return overlayBox(base, box, width, height)
}

// configLines renders the configuration summary: the file, the theme, the key
// overrides and the restart notice. Long lines are clipped to the canvas.
func (m Model) configLines(width int) []string {
	actions := m.overrideActions()

	lines := make([]string, 0, len(actions)+6)
	lines = append(lines, styles.HelpTitle.Render("configuración"))
	lines = append(lines, "archivo: "+m.configFileLabel())
	lines = append(lines, "tema: "+styles.CurrentTheme().Name)
	lines = append(lines, fmt.Sprintf("overrides: %d", len(actions)))

	if len(actions) == 0 {
		lines = append(lines, "sin overrides")
	} else {
		for _, action := range actions {
			lines = append(lines, "  "+action+": "+strings.Join(m.cfg.Keys[action], " / "))
		}
	}

	lines = append(lines, "")
	lines = append(lines, "edita el archivo y reinicia para aplicar")
	lines = append(lines, m.keys.Label(keymap.ActionConfig)+" / esc: cerrar")

	// A long path must not widen the box past the canvas and break the layout.
	limit := max(width-overlayBoxChrome, 1)
	for index, line := range lines {
		lines[index] = clipCells(line, limit)
	}

	return lines
}

// configFileLabel names the loaded file, or reports the built-in defaults.
func (m Model) configFileLabel() string {
	if strings.TrimSpace(m.cfg.ConfigPath) == "" {
		return "sin archivo (defaults)"
	}

	return m.cfg.ConfigPath
}

// overrideActions returns the actions with at least one override key, sorted.
func (m Model) overrideActions() []string {
	actions := make([]string, 0, len(m.cfg.Keys))
	for action, keys := range m.cfg.Keys {
		if len(keys) > 0 {
			actions = append(actions, action)
		}
	}

	sort.Strings(actions)

	return actions
}

// overlayToast floats the status toast over the bottom-right corner.
func (m Model) overlayToast(base string, width, height int) string {
	if m.toast == "" {
		return base
	}

	message := strings.TrimPrefix(m.toast, toastPrefix)
	text := styles.ToastIcon.Render("✓ ") + styles.ToastText.Render(message)
	box := styles.Toast.Render(text)
	boxLines := strings.Split(box, "\n")
	if len(boxLines) == 0 {
		return base
	}

	lines := strings.Split(base, "\n")
	x := max(width-lipgloss.Width(box)-1, 0)
	y := max(height-len(boxLines)-2, 0)

	for i, boxLine := range boxLines {
		row := y + i
		if row < 0 || row >= len(lines) {
			continue
		}

		lines[row] = padLine(lines[row], x) + boxLine
	}

	return strings.Join(lines, "\n")
}

// overlayBox centers an already rendered box over base without resizing base.
func overlayBox(base, box string, width, height int) string {
	boxLines := strings.Split(box, "\n")

	left := max((width-lipgloss.Width(box))/2, 0)
	top := max((height-len(boxLines))/2, 0)

	lines := strings.Split(base, "\n")
	for i, line := range boxLines {
		row := top + i
		if row < 0 || row >= len(lines) {
			continue
		}

		lines[row] = strings.Repeat(" ", left) + line
	}

	return strings.Join(lines, "\n")
}

// splitterGlyph is the colour of the shared divider: the accent marks the handle while dragging.
func (m Model) splitterGlyph() lipgloss.Style {
	if m.dragging {
		return styles.DividerFocus
	}

	return styles.Divider
}

// paintSplitter redraws the shared divider cell with the handle token.
func (m Model) paintSplitter(rows []string, treeW int) []string {
	if !m.canSplit() {
		return rows
	}

	handle := m.splitterGlyph().Render("│")

	for i := range rows {
		rows[i] = clipCells(rows[i], treeW) + handle + tailCells(rows[i], treeW+borderSide)
	}

	return rows
}

// fitBox splits a rendered view into exactly height rows, each padded to width cells.
func fitBox(view string, width, height int) []string {
	lines := strings.Split(view, "\n")
	out := make([]string, 0, max(height, 0))

	for i := 0; i < height; i++ {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}

		out = append(out, padLine(line, width))
	}

	return out
}

// padLine clips line to width cells and fills the rest with spaces.
func padLine(line string, width int) string {
	if width <= 0 {
		return ""
	}

	line = clipCells(line, width)
	if gap := width - lipgloss.Width(line); gap > 0 {
		return line + strings.Repeat(" ", gap)
	}

	return line
}

// clipCells cuts a styled string to width visible cells, keeping the ANSI intact.
func clipCells(s string, width int) string {
	if width <= 0 {
		return ""
	}

	var b strings.Builder
	visible := 0
	inEscape := false

	for _, r := range s {
		if r == 0x1b {
			inEscape = true
			b.WriteRune(r)

			continue
		}
		if inEscape {
			b.WriteRune(r)
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}

			continue
		}
		if visible >= width {
			break
		}

		b.WriteRune(r)
		visible++
	}

	return b.String()
}

// tailCells returns an ANSI line from its n-th visible cell, keeping the escapes of that cell.
func tailCells(s string, cells int) string {
	if cells <= 0 {
		return s
	}

	var pending strings.Builder
	visible := 0
	inEscape := false

	for i, r := range s {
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
			return pending.String() + s[i:]
		default:
			visible++
			pending.Reset()
		}
	}

	return ""
}

func clamp(value, low, high int) int {
	if high < low {
		return low
	}
	if value < low {
		return low
	}
	if value > high {
		return high
	}

	return value
}
