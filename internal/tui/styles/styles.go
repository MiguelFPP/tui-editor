// Package styles holds the theme catalog and shared style tokens.
package styles

import (
	"path/filepath"
	"strings"

	"charm.land/lipgloss/v2"
)

// Theme is one selectable palette plus the Chroma style that colours the preview.
type Theme struct {
	Name        string
	Description string
	ChromaStyle string

	// Canvas is the base background; Header paints the chrome bars and Selection
	// the focused row of a list. Divider draws the one-cell separators.
	Canvas    string
	Header    string
	Selection string
	Divider   string
	Modal     string

	// Foreground is the primary text, Muted the secondary one and Purple the
	// syntax/cursor accent.
	Foreground string
	Muted      string
	Accent     string
	Purple     string
	Green      string
	Red        string

	AddedBg   string
	RemovedBg string
}

// catalog is the ordered list of themes; the first one is the default.
var catalog = []Theme{
	{
		Name:        "tokyonight-night",
		Description: "Tokyo Night",
		ChromaStyle: "tokyonight-night",
		Canvas:      "#0f111a",
		Header:      "#161926",
		Selection:   "#1e2538",
		Divider:     "#1f2335",
		Modal:       "#1a1e2e",
		Foreground:  "#d8dee9",
		Muted:       "#565f89",
		Accent:      "#7aa2f7",
		Purple:      "#bb9af7",
		Green:       "#9ece6a",
		Red:         "#f7768e",
		AddedBg:     "#1f3b2d",
		RemovedBg:   "#3b1f28",
	},
	{
		Name:        "catppuccin-mocha",
		Description: "Catppuccin Mocha",
		ChromaStyle: "catppuccin-mocha",
		Canvas:      "#1e1e2e",
		Header:      "#181825",
		Selection:   "#313244",
		Divider:     "#313244",
		Modal:       "#181825",
		Foreground:  "#cdd6f4",
		Muted:       "#6c7086",
		Accent:      "#89b4fa",
		Purple:      "#cba6f7",
		Green:       "#a6e3a1",
		Red:         "#f38ba8",
		AddedBg:     "#26332a",
		RemovedBg:   "#3a2430",
	},
	{
		Name:        "dracula",
		Description: "Dracula",
		ChromaStyle: "dracula",
		Canvas:      "#282a36",
		Header:      "#21222c",
		Selection:   "#44475a",
		Divider:     "#44475a",
		Modal:       "#21222c",
		Foreground:  "#f8f8f2",
		Muted:       "#6272a4",
		Accent:      "#bd93f9",
		Purple:      "#ff79c6",
		Green:       "#50fa7b",
		Red:         "#ff5555",
		AddedBg:     "#1e3a2a",
		RemovedBg:   "#3a1e26",
	},
	{
		Name:        "gruvbox-dark",
		Description: "Gruvbox Dark",
		ChromaStyle: "gruvbox",
		Canvas:      "#1d2021",
		Header:      "#282828",
		Selection:   "#3c3836",
		Divider:     "#3c3836",
		Modal:       "#282828",
		Foreground:  "#ebdbb2",
		Muted:       "#928374",
		Accent:      "#83a598",
		Purple:      "#d3869b",
		Green:       "#b8bb26",
		Red:         "#fb4934",
		AddedBg:     "#2b331f",
		RemovedBg:   "#3a2320",
	},
}

// Themes returns a copy of the catalog in selection order.
func Themes() []Theme {
	out := make([]Theme, len(catalog))
	copy(out, catalog)

	return out
}

// DefaultTheme returns Tokyo Night, the palette the TUI ships with.
func DefaultTheme() Theme {
	return catalog[0]
}

// ThemeByName resolves a theme by its exact name, ignoring surrounding space.
func ThemeByName(name string) (Theme, bool) {
	want := strings.TrimSpace(name)
	for _, theme := range catalog {
		if theme.Name == want {
			return theme, true
		}
	}

	return Theme{}, false
}

// ThemeNames lists the catalog names in order.
func ThemeNames() []string {
	names := make([]string, 0, len(catalog))
	for _, theme := range catalog {
		names = append(names, theme.Name)
	}

	return names
}

// current is the palette the tokens were last built from.
var current Theme

// PlainCells keeps tabs untouched, so the rendered rows match the parsed text.
func PlainCells(style lipgloss.Style) lipgloss.Style {
	return style.TabWidth(lipgloss.NoTabConversion)
}

// Border frames an overlay (help, config) and the modals. Base panels never use it:
// they are separated by one-cell dividers instead.
var Border = lipgloss.NewStyle()

// BorderFocused frames a modal that owns the keyboard.
var BorderFocused = lipgloss.NewStyle()

// Help is the keymap overlay: the neutral frame plus its inner padding.
var Help = lipgloss.NewStyle()

// Chrome tokens. The header, the tab bar and the status bar share HeaderBg; the
// active tab and the focused list row share SelectionBg.
var (
	TitleBar     = lipgloss.NewStyle()
	TitleText    = lipgloss.NewStyle()
	VersionText  = lipgloss.NewStyle()
	TabBar       = lipgloss.NewStyle()
	Tab          = lipgloss.NewStyle()
	TabActive    = lipgloss.NewStyle()
	TabSeparator = lipgloss.NewStyle()
	TabControl   = lipgloss.NewStyle()
	SubBar       = lipgloss.NewStyle()
	SectionTitle = lipgloss.NewStyle()
	SubTab       = lipgloss.NewStyle()
	SubTabActive = lipgloss.NewStyle()
	HintKey      = lipgloss.NewStyle()
	HintText     = lipgloss.NewStyle()
	Divider      = lipgloss.NewStyle()
	DividerFocus = lipgloss.NewStyle()
	StatusBar    = lipgloss.NewStyle()
	StatusModule = lipgloss.NewStyle()
	StatusText   = lipgloss.NewStyle()
	FooterMeta   = lipgloss.NewStyle()
)

// Selection tokens paint a full row: the background spans the whole width and
// the thin marker on the left names the cursor.
var (
	Selection       = lipgloss.NewStyle()
	SelectionDir    = lipgloss.NewStyle()
	SelectionMarker = lipgloss.NewStyle()
)

// Overlay tokens: rounded frames are reserved for modals and toasts.
var (
	Modal      = lipgloss.NewStyle()
	ModalTitle = lipgloss.NewStyle()
	ModalHint  = lipgloss.NewStyle()
	Toast      = lipgloss.NewStyle()
	ToastText  = lipgloss.NewStyle()
	ToastIcon  = lipgloss.NewStyle()
)

// Tokens of text that never carries tabs: the layout chrome, the tree and the state lines.
var (
	Title       = lipgloss.NewStyle()
	Status      = lipgloss.NewStyle()
	HelpTitle   = lipgloss.NewStyle()
	HelpKey     = lipgloss.NewStyle()
	Placeholder = lipgloss.NewStyle()
	Spinner     = lipgloss.NewStyle()

	Dir    = lipgloss.NewStyle()
	Cursor = lipgloss.NewStyle()
	Meta   = lipgloss.NewStyle()
	Fail   = lipgloss.NewStyle()
)

// The Plain tokens keep the tabs of the rows they render: files, diffs and logs.
var (
	DiffHeader     = lipgloss.NewStyle()
	TitlePlain     = lipgloss.NewStyle()
	TabPlain       = lipgloss.NewStyle()
	TabActivePlain = lipgloss.NewStyle()
	CursorPlain    = lipgloss.NewStyle()
	MetaPlain      = lipgloss.NewStyle()
	Gutter         = lipgloss.NewStyle()
	Header         = lipgloss.NewStyle()
	Added          = lipgloss.NewStyle()
	Removed        = lipgloss.NewStyle()
	AddedLine      = lipgloss.NewStyle()
	RemovedLine    = lipgloss.NewStyle()
	FailPlain      = lipgloss.NewStyle()
)

// Apply rebuilds every token from theme and makes it the active palette.
func Apply(theme Theme) {
	current = theme

	Border = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(theme.Divider)).
		Background(lipgloss.Color(theme.Modal))
	BorderFocused = Border.BorderForeground(lipgloss.Color(theme.Accent))
	Help = Border.Padding(0, 2)

	TitleBar = lipgloss.NewStyle().Background(lipgloss.Color(theme.Header))
	TitleText = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.Foreground)).Background(lipgloss.Color(theme.Header))
	VersionText = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Muted)).Background(lipgloss.Color(theme.Header))
	TabBar = lipgloss.NewStyle().Background(lipgloss.Color(theme.Header))
	Tab = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Muted)).Background(lipgloss.Color(theme.Header))
	TabActive = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.Accent)).Background(lipgloss.Color(theme.Selection))
	TabSeparator = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Divider)).Background(lipgloss.Color(theme.Header))
	TabControl = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Muted)).Background(lipgloss.Color(theme.Header))
	SubBar = lipgloss.NewStyle().Background(lipgloss.Color(theme.Header))
	SectionTitle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.Muted)).Background(lipgloss.Color(theme.Header))
	SubTab = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Muted)).Background(lipgloss.Color(theme.Header))
	SubTabActive = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.Accent)).Background(lipgloss.Color(theme.Header)).Underline(true)
	HintKey = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Accent)).Background(lipgloss.Color(theme.Header))
	HintText = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Muted)).Background(lipgloss.Color(theme.Header))
	Divider = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Divider))
	DividerFocus = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Accent))
	StatusBar = lipgloss.NewStyle().Background(lipgloss.Color(theme.Header)).Foreground(lipgloss.Color(theme.Muted))
	StatusModule = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.Accent)).Background(lipgloss.Color(theme.Header))
	StatusText = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Muted)).Background(lipgloss.Color(theme.Header))
	FooterMeta = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Muted))

	Selection = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Foreground)).Background(lipgloss.Color(theme.Selection))
	SelectionDir = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.Accent)).Background(lipgloss.Color(theme.Selection))
	SelectionMarker = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Accent)).Background(lipgloss.Color(theme.Selection))

	Modal = Border.Padding(1, 2)
	ModalTitle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.Accent)).Background(lipgloss.Color(theme.Modal))
	ModalHint = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Muted)).Background(lipgloss.Color(theme.Modal))
	Toast = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(theme.Green)).
		Background(lipgloss.Color(theme.Modal)).
		Padding(0, 1)
	ToastText = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Foreground)).Background(lipgloss.Color(theme.Modal))
	ToastIcon = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.Green)).Background(lipgloss.Color(theme.Modal))

	Title = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.Accent))
	Status = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Muted))
	HelpTitle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.Accent))
	HelpKey = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Green))
	Placeholder = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Muted))
	Spinner = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Accent))

	Dir = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Accent))
	Cursor = Selection
	Meta = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Muted))
	Fail = lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Red))

	DiffHeader = PlainCells(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.Accent)).Background(lipgloss.Color(theme.Selection)))
	TitlePlain = PlainCells(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.Foreground)))
	TabPlain = PlainCells(lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Muted)))
	TabActivePlain = PlainCells(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.Accent)))
	CursorPlain = PlainCells(Selection)
	MetaPlain = PlainCells(lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Muted)))
	Gutter = PlainCells(lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Muted)))
	Header = PlainCells(lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Muted)))
	Added = PlainCells(lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Green)))
	Removed = PlainCells(lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Red)))
	AddedLine = PlainCells(lipgloss.NewStyle().Background(lipgloss.Color(theme.AddedBg)))
	RemovedLine = PlainCells(lipgloss.NewStyle().Background(lipgloss.Color(theme.RemovedBg)))
	FailPlain = PlainCells(lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Red)))
}

// Dot colours the bullet of one file name by extension. Directories and unknown
// extensions fall back to the muted token.
func Dot(name string) lipgloss.Style {
	ext := strings.ToLower(filepath.Ext(name))
	theme := current

	switch ext {
	case ".go":
		return lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Accent))
	case ".md", ".txt", ".rst":
		return lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Green))
	case ".json", ".yaml", ".yml", ".toml", ".ini", ".env":
		return lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Purple))
	case ".png", ".jpg", ".jpeg", ".gif", ".svg":
		return lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Red))
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Muted))
	}
}

// CurrentTheme returns the palette the tokens were last built from.
func CurrentTheme() Theme {
	return current
}

// init paints the tokens with the default palette, so the package renders on load.
func init() {
	Apply(DefaultTheme())
}
