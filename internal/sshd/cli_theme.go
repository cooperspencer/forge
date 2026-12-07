package sshd

import (
	"fmt"
	"strings"

	"github.com/cooperspencer/forge/internal/tui"
)

type themeCmd struct {
	Name string `arg:"" optional:"" help:"Theme to use in the TUI (see the list without a name)."`
}

func (x themeCmd) Run(c *CLI) error {
	if x.Name == "" {
		cur := ""
		if c.User != nil {
			cur = c.F.Store.UserTheme(c.Ctx, c.User.ID)
		}
		if cur == "" {
			cur = c.F.Cfg.Theme
		}
		cur = strings.ToLower(strings.TrimSpace(cur))
		if cur == "" {
			cur = tui.DefaultTheme.Name
		}
		for _, t := range tui.Themes {
			mark := " "
			if t.Name == cur {
				mark = "*"
			}
			kind := "dark"
			if !t.Dark {
				kind = "light"
			} else if t == tui.DefaultTheme {
				kind = "auto"
			}
			fmt.Fprintf(c.Out, "%s %-24s %-6s %s\n", mark, t.Name, kind, t.Desc)
		}
		return nil
	}
	if err := c.needUser(); err != nil {
		return err
	}
	t, ok := tui.ThemeByName(x.Name)
	if !ok {
		return fmt.Errorf("unknown theme %q; one of: %s", x.Name, strings.Join(tui.ThemeNames(), ", "))
	}
	if err := c.F.Store.SetUserTheme(c.Ctx, c.User.ID, t.Name); err != nil {
		return err
	}
	fmt.Fprintln(c.Out, "theme:", t.Name, "(takes effect in your next TUI session)")
	return nil
}
