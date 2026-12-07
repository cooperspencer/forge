package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/cooperspencer/forge/internal/heatmap"
	"github.com/cooperspencer/forge/internal/store"
	zone "github.com/lrstanley/bubblezone"
)

// Styles are built per session from that session's renderer so colour
// profile detection works correctly over SSH.
type Styles struct {
	r  *lipgloss.Renderer
	hl *highlighter
	// mouse zones of this session (see mouse.go)
	z         *zone.Manager
	frameKeys []string

	App, Header, Brand, Crumb, CrumbSep, User                  lipgloss.Style
	Footer, Key, KeyDesc, KeySep, Status, Error                lipgloss.Style
	BarKey, BarValue, BarInfo, BarUser                         lipgloss.Style
	Tab, TabActive, TabSep, TabNum                             lipgloss.Style
	SelBar, SelText, Command, Hash                             lipgloss.Style
	Title, Subtle, Faint, Bold, Accent, Box, BoxFocus          lipgloss.Style
	Selected, SelectedBlur, Row, ColHeader                     lipgloss.Style
	Add, Del, Hunk, FileHdr                                    lipgloss.Style
	Label, Badge                                               lipgloss.Style
	Input, InputFocus, Help                                    lipgloss.Style
	StatusOK, StatusFail, StatusRun, StatusWait, StatusNeutral lipgloss.Style
	Heat                                                       [heatmap.Levels]lipgloss.Style // activity graph shades
}

// The palette follows soft-serve's: pink highlights, a purple server badge,
// teal tabs and dim grays for everything secondary.
var (
	cAccent  = lipgloss.AdaptiveColor{Light: "162", Dark: "212"} // pink: keys, labels, the selection
	cAccent2 = lipgloss.AdaptiveColor{Light: "31", Dark: "36"}   // teal: active tab, links
	cText    = lipgloss.AdaptiveColor{Light: "235", Dark: "252"}
	cSubtle  = lipgloss.AdaptiveColor{Light: "243", Dark: "243"}
	cFaint   = lipgloss.AdaptiveColor{Light: "247", Dark: "241"}
	cBorder  = lipgloss.AdaptiveColor{Light: "250", Dark: "238"}
	cFocus   = lipgloss.AdaptiveColor{Light: "62", Dark: "62"}   // focused border
	cSelBar  = lipgloss.AdaptiveColor{Light: "169", Dark: "176"} // ┃ left of the selected row
	cSelBg   = lipgloss.AdaptiveColor{Light: "225", Dark: "53"}  // chosen form option
	cGreen   = lipgloss.AdaptiveColor{Light: "28", Dark: "42"}
	cRed     = lipgloss.AdaptiveColor{Light: "160", Dark: "203"}
	cYellow  = lipgloss.AdaptiveColor{Light: "136", Dark: "185"}
	cBlue    = lipgloss.AdaptiveColor{Light: "26", Dark: "75"}
	cCommand = lipgloss.AdaptiveColor{Light: "132", Dark: "168"} // clone commands

	// status bar segments
	cBarKeyBg  = lipgloss.Color("206")
	cBarKeyFg  = lipgloss.Color("228")
	cBarValBg  = lipgloss.AdaptiveColor{Light: "254", Dark: "235"}
	cBarValFg  = lipgloss.AdaptiveColor{Light: "240", Dark: "243"}
	cBarInfoBg = lipgloss.Color("212")
	cBarUserBg = lipgloss.Color("62")
	cBarLight  = lipgloss.Color("230")

	// activity graph, from no contributions to the most
	cHeat = [heatmap.Levels]lipgloss.AdaptiveColor{
		{Light: "#E5E7EB", Dark: "#2D333B"},
		{Light: "#BBF7D0", Dark: "#14532D"},
		{Light: "#4ADE80", Dark: "#15803D"},
		{Light: "#16A34A", Dark: "#22C55E"},
		{Light: "#14532D", Dark: "#86EFAC"},
	}
)

func NewStyles(r *lipgloss.Renderer) *Styles {
	s := &Styles{r: r, hl: newHighlighter(r), z: newZones()}
	ns := r.NewStyle
	s.App = ns().Foreground(cText)
	s.Header = ns().Padding(0, 1)
	s.Brand = ns().Bold(true).Foreground(lipgloss.Color("229")).Background(lipgloss.Color("57")).Padding(0, 1)
	s.Crumb = ns().Foreground(cAccent).Bold(true)
	s.CrumbSep = ns().Foreground(cFaint)
	s.User = ns().Foreground(cSubtle)
	s.Footer = ns().Padding(0, 1)
	s.Key = ns().Foreground(cSubtle)
	s.KeyDesc = ns().Foreground(cFaint)
	s.KeySep = ns().Foreground(cBorder)
	s.Status = ns().Foreground(cGreen).Background(cBarValBg)
	s.Error = ns().Foreground(cBarLight).Background(lipgloss.Color("204")).Bold(true).Padding(0, 1)
	s.BarKey = ns().Bold(true).Padding(0, 1).Foreground(cBarKeyFg).Background(cBarKeyBg)
	s.BarValue = ns().Padding(0, 1).Foreground(cBarValFg).Background(cBarValBg)
	s.BarInfo = ns().Padding(0, 1).Foreground(cBarLight).Background(cBarInfoBg)
	s.BarUser = ns().Padding(0, 1).Foreground(cBarLight).Background(cBarUserBg)
	s.Tab = ns().Foreground(cText)
	s.TabActive = ns().Foreground(cAccent2).Underline(true)
	s.TabSep = ns().Foreground(cBorder)
	s.TabNum = ns().Foreground(cFaint)
	s.SelBar = ns().Foreground(cSelBar)
	s.SelText = ns().Foreground(cAccent)
	s.Command = ns().Foreground(cCommand)
	s.Hash = ns().Foreground(cYellow)
	s.Title = ns().Bold(true).Foreground(cText)
	s.Subtle = ns().Foreground(cSubtle)
	s.Faint = ns().Foreground(cFaint)
	s.Bold = ns().Bold(true)
	s.Accent = ns().Foreground(cAccent2)
	s.Box = ns().Border(lipgloss.RoundedBorder()).BorderForeground(cBorder).Padding(0, 1)
	s.BoxFocus = s.Box.BorderForeground(cFocus)
	s.Selected = ns().Background(cSelBg).Foreground(cAccent).Bold(true)
	s.SelectedBlur = ns().Foreground(cSubtle)
	s.Row = ns()
	s.ColHeader = ns().Foreground(cFaint)
	s.Add = ns().Foreground(cGreen)
	s.Del = ns().Foreground(cRed)
	s.Hunk = ns().Foreground(cBlue)
	s.FileHdr = ns().Bold(true).Foreground(cAccent2)
	s.Label = ns().Foreground(cAccent).Bold(true)
	s.Badge = ns().Padding(0, 1).Foreground(cBarLight).Background(cBorder)
	s.Input = ns().Border(lipgloss.RoundedBorder()).BorderForeground(cBorder).Padding(0, 1)
	s.InputFocus = s.Input.BorderForeground(cFocus)
	s.Help = ns().Border(lipgloss.RoundedBorder()).BorderForeground(cFocus).Padding(1, 2)
	s.StatusOK = ns().Foreground(cGreen)
	s.StatusFail = ns().Foreground(cRed)
	s.StatusRun = ns().Foreground(cYellow)
	s.StatusWait = ns().Foreground(cBlue)
	s.StatusNeutral = ns().Foreground(cSubtle)
	for i, c := range cHeat {
		s.Heat[i] = ns().Foreground(c)
	}
	return s
}

// StatusIcon renders a coloured glyph + word for CI / issue states.
func (s *Styles) StatusIcon(status string) string {
	switch status {
	case store.StatusSuccess:
		return s.StatusOK.Render("✓")
	case store.StatusFailure, store.StatusError:
		return s.StatusFail.Render("✗")
	case store.StatusRunning:
		return s.StatusRun.Render("●")
	case store.StatusQueued, store.StatusPending, store.StatusBlocked:
		return s.StatusWait.Render("○")
	case store.StatusApproval:
		return s.Label.Render("◇")
	case store.StatusCancelled:
		return s.StatusNeutral.Render("⊘")
	case store.StatusSkipped:
		return s.StatusNeutral.Render("↷")
	case "open":
		return s.StatusOK.Render("●")
	case "closed":
		return s.StatusFail.Render("●")
	case "merged":
		return lipgloss.NewStyle().Foreground(cAccent).Render("◆")
	}
	return s.Faint.Render("·")
}

func (s *Styles) StatusText(status string) string {
	st := s.StatusNeutral
	switch status {
	case store.StatusSuccess, "open":
		st = s.StatusOK
	case store.StatusFailure, store.StatusError, "closed":
		st = s.StatusFail
	case store.StatusRunning:
		st = s.StatusRun
	case store.StatusQueued, store.StatusPending, store.StatusBlocked:
		st = s.StatusWait
	case "merged", store.StatusApproval:
		st = s.Label
	}
	label := status
	if status == store.StatusApproval {
		label = "needs approval"
	}
	return s.StatusIcon(status) + " " + st.Render(label)
}

func ago(t time.Time) string {
	if t.Unix() <= 0 {
		return "—"
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
	return t.Format("2006-01-02")
}

func dur(d time.Duration) string {
	if d <= 0 {
		return "—"
	}
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
	}
	return fmt.Sprintf("%dh%02dm", int(d.Hours()), int(d.Minutes())%60)
}

func humanSize(n int64) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	case n < 1024*1024*1024:
		return fmt.Sprintf("%.1f MB", float64(n)/1024/1024)
	}
	return fmt.Sprintf("%.1f GB", float64(n)/1024/1024/1024)
}

// colorDiff styles a unified diff patch line by line.
func (s *Styles) colorDiff(patch string, width int) string {
	var b strings.Builder
	for _, l := range strings.Split(strings.TrimRight(patch, "\n"), "\n") {
		l = expandTabs(l)
		switch {
		case strings.HasPrefix(l, "@@"):
			b.WriteString(s.Hunk.Render(l))
		case strings.HasPrefix(l, "+"):
			b.WriteString(s.Add.Render(l))
		case strings.HasPrefix(l, "-"):
			b.WriteString(s.Del.Render(l))
		default:
			b.WriteString(l)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func expandTabs(s string) string { return strings.ReplaceAll(s, "\t", "    ") }

func shortSHA(s string) string {
	if len(s) > 8 {
		return s[:8]
	}
	return s
}

func trimRef(ref string) string {
	ref = strings.TrimPrefix(ref, "refs/heads/")
	ref = strings.TrimPrefix(ref, "refs/tags/")
	return ref
}

// TextInput returns a text input drawn with the session's renderer. The
// bubbles defaults use lipgloss's global renderer, which on the server sees
// no terminal and strips every attribute: the cursor (reverse video) and
// placeholder colour would never reach the user's terminal.
func (s *Styles) TextInput() textinput.Model {
	ns := s.r.NewStyle
	ti := textinput.New()
	ti.PromptStyle = ns().Foreground(cAccent)
	ti.TextStyle = ns().Foreground(cText)
	ti.PlaceholderStyle = ns().Foreground(cFaint)
	ti.CompletionStyle = ns().Foreground(cFaint)
	ti.Cursor.Style = ns().Foreground(cText)
	ti.Cursor.TextStyle = ns().Foreground(cText)
	// a steady cursor: blinking would repaint the screen over SSH twice a second
	ti.Cursor.SetMode(cursor.CursorStatic)
	return ti
}

// TextArea is TextInput for multi-line fields.
func (s *Styles) TextArea() textarea.Model {
	ns := s.r.NewStyle
	ta := textarea.New()
	focused := textarea.Style{
		Base:             ns(),
		CursorLine:       ns(),
		CursorLineNumber: ns().Foreground(cSubtle),
		EndOfBuffer:      ns().Foreground(cFaint),
		LineNumber:       ns().Foreground(cFaint),
		Placeholder:      ns().Foreground(cFaint),
		Prompt:           ns().Foreground(cAccent),
		Text:             ns().Foreground(cText),
	}
	blurred := focused
	blurred.Text = ns().Foreground(cSubtle)
	ta.FocusedStyle, ta.BlurredStyle = focused, blurred
	ta.Cursor.Style = ns().Foreground(cText)
	ta.Cursor.TextStyle = ns().Foreground(cText)
	ta.Cursor.SetMode(cursor.CursorStatic)
	return ta
}
