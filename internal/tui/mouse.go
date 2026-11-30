package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	zone "github.com/lrstanley/bubblezone"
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
	return m.Action == tea.MouseActionPress && m.Button == tea.MouseButtonLeft
}

// keyTypes maps key names ("enter", "ctrl+s", "shift+tab") to their types.
var keyTypes = func() map[string]tea.KeyType {
	m := map[string]tea.KeyType{}
	for kt := tea.KeyType(-128); kt <= 127; kt++ {
		if kt == tea.KeyRunes {
			continue
		}
		if s := (tea.Key{Type: kt}).String(); s != "" && !strings.HasPrefix(s, "runes") {
			if _, dup := m[s]; !dup {
				m[s] = kt
			}
		}
	}
	return m
}()

// keyMsg turns a key name as Keys() lists it into the key press it stands
// for. Combined hints ("a/E/D", "1-9", "↑/↓") have no single key: false.
func keyMsg(key string) (tea.KeyMsg, bool) {
	if key == "space" || key == " " {
		return tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}, true
	}
	if kt, ok := keyTypes[key]; ok {
		return tea.KeyMsg{Type: kt}, true
	}
	if r := []rune(key); len(r) == 1 && r[0] > ' ' {
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: r}, true
	}
	return tea.KeyMsg{}, false
}
