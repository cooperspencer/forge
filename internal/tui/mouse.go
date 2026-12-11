package tui

import (
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	zone "github.com/lrstanley/bubblezone/v2"
)

// Mouse support: views mark clickable regions with Zone (or KeyZone), App.View
// scans the finished frame to learn where they ended up, and a click is
// matched against them with Hit. Zone ids are structural ("row:3", "tab:1"),
// not content, so the per-session manager's id table stays small.

// Zone marks v as the clickable region id.
func (s *Styles) Zone(id, v string) string { return s.z.Mark(id, v) }

// KeyZone marks v so a click on it acts like pressing key (footer hints,
// dialog buttons). Keys that can't be turned into a key press are left plain.
func (s *Styles) KeyZone(key, v string) string {
	if _, ok := keyMsg(key); !ok {
		return v
	}
	s.frameKeys = append(s.frameKeys, key)
	return s.z.Mark("key:"+key, v)
}

// Hit reports whether the mouse event lies in the zone id of the last frame.
func (s *Styles) Hit(id string, m tea.MouseMsg) bool {
	z := s.z.Get(id)
	return z != nil && z.InBounds(m)
}

// HitPos is Hit that also returns the position inside the zone.
func (s *Styles) HitPos(id string, m tea.MouseMsg) (x, y int, ok bool) {
	z := s.z.Get(id)
	if z == nil || !z.InBounds(m) {
		return 0, 0, false
	}
	x, y = z.Pos(m)
	return x, y, true
}

// frame starts a new frame (App.View) and scan finishes it.
func (s *Styles) frame()                  { s.frameKeys = s.frameKeys[:0] }
func (s *Styles) scan(view string) string { return s.z.Scan(view) }

// Close stops the zone manager's worker; the session is over.
func (s *Styles) Close() { s.z.Close() }

func newZones() *zone.Manager { return zone.New() }

func isClick(m tea.MouseMsg) bool {
	c, ok := m.(tea.MouseClickMsg)
	return ok && c.Button == tea.MouseLeft
}

// specialKeys maps named keys ("enter", "shift+tab", "up", …) to KeyPressMsg.
var specialKeys = map[string]tea.KeyPressMsg{
	"enter":     {Code: tea.KeyEnter},
	"esc":       {Code: tea.KeyEscape},
	"tab":       {Code: tea.KeyTab},
	"shift+tab": {Code: tea.KeyTab, Mod: tea.ModShift},
	"backspace": {Code: tea.KeyBackspace},
	"delete":    {Code: tea.KeyDelete},
	"up":        {Code: tea.KeyUp},
	"down":      {Code: tea.KeyDown},
	"left":      {Code: tea.KeyLeft},
	"right":     {Code: tea.KeyRight},
	"home":      {Code: tea.KeyHome},
	"end":       {Code: tea.KeyEnd},
	"pgup":      {Code: tea.KeyPgUp},
	"pgdown":    {Code: tea.KeyPgDown},
	"space":     {Code: tea.KeySpace, Text: " "},
	" ":         {Code: tea.KeySpace, Text: " "},
}

// keyMsg turns a key name as Keys() lists it into the key press it stands
// for. Combined hints ("a/E/D", "1-9", "↑/↓") have no single key: false.
func keyMsg(key string) (tea.KeyPressMsg, bool) {
	if k, ok := specialKeys[key]; ok {
		return k, true
	}
	if rest, ok := strings.CutPrefix(key, "ctrl+"); ok {
		r := []rune(rest)
		if len(r) == 1 && r[0] > ' ' {
			return tea.KeyPressMsg{Code: unicode.ToLower(r[0]), Mod: tea.ModCtrl}, true
		}
		return tea.KeyPressMsg{}, false
	}
	if r := []rune(key); len(r) == 1 && r[0] > ' ' {
		return tea.KeyPressMsg{Code: r[0], Text: key}, true
	}
	return tea.KeyPressMsg{}, false
}
