package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

// TestGuardKeys: a tab's listed actions check permission when pressed;
// other keys fall through untouched.
func TestGuardKeys(t *testing.T) {
	ran := ""
	allowed := true
	tab := guardKeys(&Tab{Keys: []Key{{"d", "delete"}}, Handle: func(k string, _ *Row) (tea.Cmd, bool) {
		ran = k
		return nil, true
	}}, func() bool { return allowed })

	tab.Handle("d", nil)
	if ran != "d" {
		t.Fatal("allowed action didn't run")
	}
	ran, allowed = "", false
	if cmd, ok := tab.Handle("d", nil); !ok || cmd == nil || ran != "" {
		t.Fatalf("denied action ran (ran=%q, handled=%v)", ran, ok)
	}
	if tab.Handle("x", nil); ran != "x" {
		t.Fatal("unlisted key should fall through to the tab")
	}
}

// TestSidebar: wide pages put the tabs in a sidebar left of the content,
// narrow ones in a line above it; every line fills the width exactly and
// the sidebar scrolls to keep the active tab in view.
func TestSidebar(t *testing.T) {
	st := stylesFor(colorprofile.TrueColor)
	defer st.Close()
	var tabs []*Tab
	for i := range 14 {
		tabs = append(tabs, &Tab{Name: fmt.Sprintf("Tab %d", i), List: NewList(st, Column{Title: "NAME", Flex: 1}),
			Load: func() []Row { return []Row{{Cols: []string{fmt.Sprintf("row of %d", i)}}} }})
	}
	p := NewTabPage(&Ctx{St: st}, "x", tabs)
	p.SetSize(100, 20)
	p.Init()
	lines := strings.Split(ansi.Strip(p.View()), "\n")
	if len(lines) != 20 {
		t.Fatalf("%d lines, want 20", len(lines))
	}
	for i, l := range lines {
		if ansi.StringWidth(l) != 100 {
			t.Errorf("line %d is %d wide: %q", i, ansi.StringWidth(l), l)
		}
	}
	if !strings.HasPrefix(lines[0], "▍ Tab 0") || !strings.Contains(lines[0], "│") || !strings.Contains(lines[1], "row of 0") {
		t.Errorf("sidebar with the first tab active, its list beside it:\n%s", strings.Join(lines[:3], "\n"))
	}
	if tabs[0].List.w != 100-p.sideW() {
		t.Errorf("list width %d, want the content width %d", tabs[0].List.w, 100-p.sideW())
	}

	// short: the sidebar scrolls to the active (last) tab
	p.SetSize(100, 6)
	p.t.Active = 13
	p.reload()
	v := ansi.Strip(p.View())
	if !strings.Contains(v, "▍ Tab 13") || !strings.Contains(v, "↑ more") || strings.Contains(v, "Tab 0 ") {
		t.Errorf("scrolled sidebar:\n%s", v)
	}

	// narrow: a tab line instead
	p.SetSize(60, 20)
	lines = strings.Split(ansi.Strip(p.View()), "\n")
	if p.sideW() != 0 || strings.Contains(lines[0], "│") || !strings.HasPrefix(lines[1], "────") {
		t.Errorf("narrow page should have a tab line:\n%s", strings.Join(lines[:3], "\n"))
	}
}
