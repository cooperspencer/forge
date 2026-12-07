package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/cooperspencer/forge/internal/heatmap"
)

// Theme is a session's colour palette. The default theme adapts to the
// terminal's background; the others are fixed palettes of popular editor
// themes and paint their own background (see Styles.paint).
type Theme struct {
	Name string
	Desc string
	Dark bool // meant for a dark background

	// Bg is the background painted behind the whole TUI; nil (the default
	// theme) leaves the terminal's own.
	Bg lipgloss.TerminalColor

	Accent, Accent2, Text, Subtle, Faint, Border lipgloss.TerminalColor
	SelBg, SelBg2, Bar                           lipgloss.TerminalColor
	Green, Red, Yellow, Blue, Pink, Teal         lipgloss.TerminalColor
	OnAccent                                     lipgloss.TerminalColor // text on the accent (brand, badges)
	OnColor                                      lipgloss.TerminalColor // text on status and lane colours
	Heat                                         [heatmap.Levels]lipgloss.TerminalColor

	// syntax highlighting and diffs
	SynKeyword, SynString, SynComment, SynConstant lipgloss.TerminalColor
	SynFunction, SynType, SynTag                   lipgloss.TerminalColor
	DiffAddBg, DiffDelBg                           lipgloss.TerminalColor
}

// DefaultTheme is forge's own palette, adapting to light and dark terminals.
var DefaultTheme = &Theme{
	Name: "default", Desc: "forge's own, follows your terminal's light or dark background", Dark: true,
	Accent:   lipgloss.AdaptiveColor{Light: "#6D28D9", Dark: "#A78BFA"},
	Accent2:  lipgloss.AdaptiveColor{Light: "#0E7490", Dark: "#67E8F9"},
	Text:     lipgloss.AdaptiveColor{Light: "#1F2937", Dark: "#E5E7EB"},
	Subtle:   lipgloss.AdaptiveColor{Light: "#6B7280", Dark: "#9CA3AF"},
	Faint:    lipgloss.AdaptiveColor{Light: "#9CA3AF", Dark: "#6B7280"},
	Border:   lipgloss.AdaptiveColor{Light: "#D1D5DB", Dark: "#374151"},
	SelBg:    lipgloss.AdaptiveColor{Light: "#EDE9FE", Dark: "#2E1065"},
	SelBg2:   lipgloss.AdaptiveColor{Light: "#F3F4F6", Dark: "#1F2937"},
	Bar:      lipgloss.AdaptiveColor{Light: "#F3F4F6", Dark: "#1A1D24"},
	Green:    lipgloss.AdaptiveColor{Light: "#15803D", Dark: "#4ADE80"},
	Red:      lipgloss.AdaptiveColor{Light: "#B91C1C", Dark: "#F87171"},
	Yellow:   lipgloss.AdaptiveColor{Light: "#A16207", Dark: "#FACC15"},
	Blue:     lipgloss.AdaptiveColor{Light: "#1D4ED8", Dark: "#60A5FA"},
	Pink:     lipgloss.AdaptiveColor{Light: "#BE185D", Dark: "#F472B6"},
	Teal:     lipgloss.AdaptiveColor{Light: "#0F766E", Dark: "#2DD4BF"},
	OnAccent: lipgloss.Color("#FFFFFF"),
	OnColor:  lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#111827"},
	Heat: [heatmap.Levels]lipgloss.TerminalColor{
		lipgloss.AdaptiveColor{Light: "#E5E7EB", Dark: "#2D333B"},
		lipgloss.AdaptiveColor{Light: "#BBF7D0", Dark: "#14532D"},
		lipgloss.AdaptiveColor{Light: "#4ADE80", Dark: "#15803D"},
		lipgloss.AdaptiveColor{Light: "#16A34A", Dark: "#22C55E"},
		lipgloss.AdaptiveColor{Light: "#14532D", Dark: "#86EFAC"},
	},
	// GitHub-like syntax colours
	SynKeyword:  lipgloss.AdaptiveColor{Light: "#CF222E", Dark: "#FF7B72"},
	SynString:   lipgloss.AdaptiveColor{Light: "#0A3069", Dark: "#A5D6FF"},
	SynComment:  lipgloss.AdaptiveColor{Light: "#6E7781", Dark: "#8B949E"},
	SynConstant: lipgloss.AdaptiveColor{Light: "#0550AE", Dark: "#79C0FF"},
	SynFunction: lipgloss.AdaptiveColor{Light: "#8250DF", Dark: "#D2A8FF"},
	SynType:     lipgloss.AdaptiveColor{Light: "#953800", Dark: "#FFA657"},
	SynTag:      lipgloss.AdaptiveColor{Light: "#116329", Dark: "#7EE787"},
	DiffAddBg:   lipgloss.AdaptiveColor{Light: "#E6FFEC", Dark: "#12261E"},
	DiffDelBg:   lipgloss.AdaptiveColor{Light: "#FFEBE9", Dark: "#2D1215"},
}

// palette is the compact form of a fixed theme; the rest is mixed from it.
type palette struct {
	name, desc                           string
	dark                                 bool
	bg                                   string // the theme's background (only mixed into tints)
	surface                              string // raised background: header bar, selection base
	border                               string
	text                                 string
	subtle                               string // "" = mixed from text and bg
	faint                                string
	accent                               string
	accent2                              string
	red, green, yellow, blue, pink, teal string
	// syntax: keyword, string, function, type, number/constant, comment
	kw, str, fn, typ, num, comment string
}

func (p palette) theme() *Theme {
	c := func(hex string) lipgloss.TerminalColor { return lipgloss.Color(hex) }
	subtle := p.subtle
	if subtle == "" {
		subtle = mix(p.text, p.bg, 0.3)
	}
	t := &Theme{
		Name: p.name, Desc: p.desc, Dark: p.dark,
		Bg:     c(p.bg),
		Accent: c(p.accent), Accent2: c(p.accent2), Text: c(p.text), Subtle: c(subtle), Faint: c(p.faint), Border: c(p.border),
		SelBg:  c(mix(p.surface, p.accent, 0.22)),
		SelBg2: c(p.surface),
		Bar:    c(mix(p.bg, p.surface, 0.75)),
		Green:  c(p.green), Red: c(p.red), Yellow: c(p.yellow), Blue: c(p.blue), Pink: c(p.pink), Teal: c(p.teal),
		OnAccent: c(p.bg), OnColor: c(p.bg),
		SynKeyword: c(p.kw), SynString: c(p.str), SynComment: c(p.comment), SynConstant: c(p.num),
		SynFunction: c(p.fn), SynType: c(p.typ), SynTag: c(p.red),
		DiffAddBg: c(mix(p.bg, p.green, 0.16)), DiffDelBg: c(mix(p.bg, p.red, 0.16)),
	}
	t.Heat[0] = c(p.surface)
	for i := 1; i < heatmap.Levels; i++ {
		t.Heat[i] = c(mix(p.bg, p.green, 0.15+0.85*float64(i)/float64(heatmap.Levels-1)))
	}
	return t
}

// mix blends two #RRGGBB colours: f=0 is a, f=1 is b.
func mix(a, b string, f float64) string {
	var ar, ag, ab, br, bg, bb int
	fmt.Sscanf(strings.TrimPrefix(a, "#"), "%02x%02x%02x", &ar, &ag, &ab)
	fmt.Sscanf(strings.TrimPrefix(b, "#"), "%02x%02x%02x", &br, &bg, &bb)
	m := func(x, y int) int { return int(float64(x) + (float64(y)-float64(x))*f + 0.5) }
	return fmt.Sprintf("#%02X%02X%02X", m(ar, br), m(ag, bg), m(ab, bb))
}

var palettes = []palette{
	// Catppuccin — https://catppuccin.com/palette
	{name: "catppuccin-mocha", desc: "Catppuccin, the darkest flavour", dark: true,
		bg: "#1E1E2E", surface: "#313244", border: "#45475A", text: "#CDD6F4", subtle: "#A6ADC8", faint: "#6C7086",
		accent: "#CBA6F7", accent2: "#74C7EC", red: "#F38BA8", green: "#A6E3A1", yellow: "#F9E2AF", blue: "#89B4FA", pink: "#F5C2E7", teal: "#94E2D5",
		kw: "#CBA6F7", str: "#A6E3A1", fn: "#89B4FA", typ: "#F9E2AF", num: "#FAB387", comment: "#9399B2"},
	{name: "catppuccin-macchiato", desc: "Catppuccin, medium contrast", dark: true,
		bg: "#24273A", surface: "#363A4F", border: "#494D64", text: "#CAD3F5", subtle: "#A5ADCB", faint: "#6E738D",
		accent: "#C6A0F6", accent2: "#7DC4E4", red: "#ED8796", green: "#A6DA95", yellow: "#EED49F", blue: "#8AADF4", pink: "#F5BDE6", teal: "#8BD5CA",
		kw: "#C6A0F6", str: "#A6DA95", fn: "#8AADF4", typ: "#EED49F", num: "#F5A97F", comment: "#939AB7"},
	{name: "catppuccin-frappe", desc: "Catppuccin, muted and soft", dark: true,
		bg: "#303446", surface: "#414559", border: "#51576D", text: "#C6D0F5", subtle: "#A5ADCE", faint: "#737994",
		accent: "#CA9EE6", accent2: "#85C1DC", red: "#E78284", green: "#A6D189", yellow: "#E5C890", blue: "#8CAAEE", pink: "#F4B8E4", teal: "#81C8BE",
		kw: "#CA9EE6", str: "#A6D189", fn: "#8CAAEE", typ: "#E5C890", num: "#EF9F76", comment: "#949CBB"},
	{name: "catppuccin-latte", desc: "Catppuccin, the light flavour",
		bg: "#EFF1F5", surface: "#DCE0E8", border: "#BCC0CC", text: "#4C4F69", subtle: "#6C6F85", faint: "#9CA0B0",
		accent: "#8839EF", accent2: "#209FB5", red: "#D20F39", green: "#40A02B", yellow: "#DF8E1D", blue: "#1E66F5", pink: "#EA76CB", teal: "#179299",
		kw: "#8839EF", str: "#40A02B", fn: "#1E66F5", typ: "#DF8E1D", num: "#FE640B", comment: "#7C7F93"},

	// Nord — https://www.nordtheme.com
	{name: "nord", desc: "arctic, north-bluish", dark: true,
		bg: "#2E3440", surface: "#3B4252", border: "#4C566A", text: "#D8DEE9", faint: "#616E88",
		accent: "#88C0D0", accent2: "#8FBCBB", red: "#BF616A", green: "#A3BE8C", yellow: "#EBCB8B", blue: "#81A1C1", pink: "#B48EAD", teal: "#8FBCBB",
		kw: "#81A1C1", str: "#A3BE8C", fn: "#88C0D0", typ: "#8FBCBB", num: "#B48EAD", comment: "#616E88"},

	// One Dark — Atom's default
	{name: "onedark", desc: "Atom's One Dark", dark: true,
		bg: "#282C34", surface: "#2C313C", border: "#3E4451", text: "#ABB2BF", faint: "#5C6370",
		accent: "#61AFEF", accent2: "#56B6C2", red: "#E06C75", green: "#98C379", yellow: "#E5C07B", blue: "#61AFEF", pink: "#C678DD", teal: "#56B6C2",
		kw: "#C678DD", str: "#98C379", fn: "#61AFEF", typ: "#E5C07B", num: "#D19A66", comment: "#5C6370"},

	// Monokai — the TextMate classic, and Monokai Pro with its filters
	{name: "monokai", desc: "the classic Monokai", dark: true,
		bg: "#272822", surface: "#3E3D32", border: "#49483E", text: "#F8F8F2", faint: "#75715E",
		accent: "#AE81FF", accent2: "#66D9EF", red: "#F92672", green: "#A6E22E", yellow: "#E6DB74", blue: "#66D9EF", pink: "#FD971F", teal: "#66D9EF",
		kw: "#F92672", str: "#E6DB74", fn: "#A6E22E", typ: "#66D9EF", num: "#AE81FF", comment: "#75715E"},
	{name: "monokai-pro", desc: "Monokai Pro", dark: true,
		bg: "#2D2A2E", surface: "#403E41", border: "#5B595C", text: "#FCFCFA", subtle: "#C1C0C0", faint: "#727072",
		accent: "#AB9DF2", accent2: "#78DCE8", red: "#FF6188", green: "#A9DC76", yellow: "#FFD866", blue: "#78DCE8", pink: "#FC9867", teal: "#78DCE8",
		kw: "#FF6188", str: "#FFD866", fn: "#A9DC76", typ: "#78DCE8", num: "#AB9DF2", comment: "#727072"},
	{name: "monokai-pro-machine", desc: "Monokai Pro, Machine filter", dark: true,
		bg: "#273136", surface: "#3A4449", border: "#545F62", text: "#F2FFFC", subtle: "#B8C4C3", faint: "#6B7678",
		accent: "#BAA0F8", accent2: "#7CD5F1", red: "#FF6D7E", green: "#A2E57B", yellow: "#FFED72", blue: "#7CD5F1", pink: "#FFB270", teal: "#7CD5F1",
		kw: "#FF6D7E", str: "#FFED72", fn: "#A2E57B", typ: "#7CD5F1", num: "#BAA0F8", comment: "#6B7678"},
	{name: "monokai-pro-octagon", desc: "Monokai Pro, Octagon filter", dark: true,
		bg: "#282A3A", surface: "#3A3D4B", border: "#535763", text: "#EAF2F1", subtle: "#B2B9BD", faint: "#696D77",
		accent: "#C39AC9", accent2: "#9CD1BB", red: "#FF657A", green: "#BAD761", yellow: "#FFD76D", blue: "#9CD1BB", pink: "#FF9B5E", teal: "#9CD1BB",
		kw: "#FF657A", str: "#FFD76D", fn: "#BAD761", typ: "#9CD1BB", num: "#C39AC9", comment: "#696D77"},
	{name: "monokai-pro-ristretto", desc: "Monokai Pro, Ristretto filter", dark: true,
		bg: "#2C2525", surface: "#403838", border: "#5B5353", text: "#FFF1F3", subtle: "#C3B7B8", faint: "#72696A",
		accent: "#A8A9EB", accent2: "#85DACC", red: "#FD6883", green: "#ADDA78", yellow: "#F9CC6C", blue: "#85DACC", pink: "#F38D70", teal: "#85DACC",
		kw: "#FD6883", str: "#F9CC6C", fn: "#ADDA78", typ: "#85DACC", num: "#A8A9EB", comment: "#72696A"},
	{name: "monokai-pro-spectrum", desc: "Monokai Pro, Spectrum filter", dark: true,
		bg: "#222222", surface: "#363537", border: "#525053", text: "#F7F1FF", subtle: "#BAB6C0", faint: "#69676C",
		accent: "#948AE3", accent2: "#5AD4E6", red: "#FC618D", green: "#7BD88F", yellow: "#FCE566", blue: "#5AD4E6", pink: "#FD9353", teal: "#5AD4E6",
		kw: "#FC618D", str: "#FCE566", fn: "#7BD88F", typ: "#5AD4E6", num: "#948AE3", comment: "#69676C"},
	{name: "monokai-pro-light", desc: "Monokai Pro, Light filter",
		bg: "#FAF4F2", surface: "#EDE7E5", border: "#D3CDCC", text: "#29242A", subtle: "#706B6E", faint: "#A59FA0",
		accent: "#7058BE", accent2: "#1C8CA8", red: "#E14775", green: "#269D69", yellow: "#CC7A0A", blue: "#1C8CA8", pink: "#E16032", teal: "#1C8CA8",
		kw: "#E14775", str: "#CC7A0A", fn: "#269D69", typ: "#1C8CA8", num: "#7058BE", comment: "#A59FA0"},

	// more favourites
	{name: "dracula", desc: "Dracula", dark: true,
		bg: "#282A36", surface: "#343746", border: "#44475A", text: "#F8F8F2", faint: "#6272A4",
		accent: "#BD93F9", accent2: "#8BE9FD", red: "#FF5555", green: "#50FA7B", yellow: "#F1FA8C", blue: "#8BE9FD", pink: "#FF79C6", teal: "#8BE9FD",
		kw: "#FF79C6", str: "#F1FA8C", fn: "#50FA7B", typ: "#8BE9FD", num: "#BD93F9", comment: "#6272A4"},
	{name: "gruvbox-dark", desc: "Gruvbox, retro groove", dark: true,
		bg: "#282828", surface: "#3C3836", border: "#504945", text: "#EBDBB2", subtle: "#BDAE93", faint: "#928374",
		accent: "#FE8019", accent2: "#8EC07C", red: "#FB4934", green: "#B8BB26", yellow: "#FABD2F", blue: "#83A598", pink: "#D3869B", teal: "#8EC07C",
		kw: "#FB4934", str: "#B8BB26", fn: "#8EC07C", typ: "#FABD2F", num: "#D3869B", comment: "#928374"},
	{name: "gruvbox-light", desc: "Gruvbox, light",
		bg: "#FBF1C7", surface: "#EBDBB2", border: "#D5C4A1", text: "#3C3836", subtle: "#665C54", faint: "#928374",
		accent: "#AF3A03", accent2: "#427B58", red: "#9D0006", green: "#79740E", yellow: "#B57614", blue: "#076678", pink: "#8F3F71", teal: "#427B58",
		kw: "#9D0006", str: "#79740E", fn: "#427B58", typ: "#B57614", num: "#8F3F71", comment: "#928374"},
	{name: "tokyo-night", desc: "Tokyo Night", dark: true,
		bg: "#1A1B26", surface: "#292E42", border: "#3B4261", text: "#C0CAF5", subtle: "#A9B1D6", faint: "#565F89",
		accent: "#7AA2F7", accent2: "#7DCFFF", red: "#F7768E", green: "#9ECE6A", yellow: "#E0AF68", blue: "#7AA2F7", pink: "#BB9AF7", teal: "#73DACA",
		kw: "#BB9AF7", str: "#9ECE6A", fn: "#7AA2F7", typ: "#2AC3DE", num: "#FF9E64", comment: "#565F89"},
	{name: "rose-pine", desc: "Rosé Pine", dark: true,
		bg: "#191724", surface: "#26233A", border: "#403D52", text: "#E0DEF4", subtle: "#908CAA", faint: "#6E6A86",
		accent: "#C4A7E7", accent2: "#9CCFD8", red: "#EB6F92", green: "#9CCFD8", yellow: "#F6C177", blue: "#31748F", pink: "#EBBCBA", teal: "#31748F",
		kw: "#31748F", str: "#F6C177", fn: "#EBBCBA", typ: "#9CCFD8", num: "#C4A7E7", comment: "#6E6A86"},
	{name: "kanagawa", desc: "Kanagawa, after Hokusai's wave", dark: true,
		bg: "#1F1F28", surface: "#2A2A37", border: "#54546D", text: "#DCD7BA", subtle: "#C8C093", faint: "#727169",
		accent: "#957FB8", accent2: "#7FB4CA", red: "#E46876", green: "#98BB6C", yellow: "#E6C384", blue: "#7E9CD8", pink: "#D27E99", teal: "#7AA89F",
		kw: "#957FB8", str: "#98BB6C", fn: "#7E9CD8", typ: "#7AA89F", num: "#D27E99", comment: "#727169"},
	{name: "everforest", desc: "Everforest, comfortable green", dark: true,
		bg: "#2D353B", surface: "#3D484D", border: "#475258", text: "#D3C6AA", subtle: "#9DA9A0", faint: "#7A8478",
		accent: "#83C092", accent2: "#7FBBB3", red: "#E67E80", green: "#A7C080", yellow: "#DBBC7F", blue: "#7FBBB3", pink: "#D699B6", teal: "#83C092",
		kw: "#E67E80", str: "#A7C080", fn: "#83C092", typ: "#DBBC7F", num: "#D699B6", comment: "#859289"},
	{name: "solarized-dark", desc: "Solarized, dark", dark: true,
		bg: "#002B36", surface: "#073642", border: "#20505C", text: "#93A1A1", subtle: "#839496", faint: "#586E75",
		accent: "#268BD2", accent2: "#2AA198", red: "#DC322F", green: "#859900", yellow: "#B58900", blue: "#268BD2", pink: "#D33682", teal: "#2AA198",
		kw: "#859900", str: "#2AA198", fn: "#268BD2", typ: "#B58900", num: "#D33682", comment: "#586E75"},
	{name: "solarized-light", desc: "Solarized, light",
		bg: "#FDF6E3", surface: "#EEE8D5", border: "#D9D2BF", text: "#586E75", subtle: "#657B83", faint: "#93A1A1",
		accent: "#268BD2", accent2: "#2AA198", red: "#DC322F", green: "#859900", yellow: "#B58900", blue: "#268BD2", pink: "#D33682", teal: "#2AA198",
		kw: "#859900", str: "#2AA198", fn: "#268BD2", typ: "#B58900", num: "#D33682", comment: "#93A1A1"},
}

// Themes lists every theme, the default first.
var Themes = func() []*Theme {
	ts := []*Theme{DefaultTheme}
	for _, p := range palettes {
		ts = append(ts, p.theme())
	}
	return ts
}()

// ThemeByName finds a theme; ok is false for an unknown name, which gets
// the default.
func ThemeByName(name string) (*Theme, bool) {
	name = strings.ToLower(strings.TrimSpace(name))
	for _, t := range Themes {
		if t.Name == name {
			return t, true
		}
	}
	return DefaultTheme, name == ""
}

// ThemeNames lists the theme names, for help texts and validation.
func ThemeNames() []string {
	var ns []string
	for _, t := range Themes {
		ns = append(ns, t.Name)
	}
	return ns
}
