package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var PagerWidthOnFocus = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Render a selected diff at the focused panel's width after leaving the half-width preview",
	Width:       120,
	Height:      30,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.ScreenMode = "half"
		cfg.GetUserConfig().Git.Pagers = []config.PagingConfig{{Pager: "printf 'pager '; stty size </dev/tty; cat"}}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("a", "initial a\n").CreateFileAndAdd("b", "initial b\n").Commit("initial")
		shell.UpdateFile("a", "modified a\n").UpdateFile("b", "modified b\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// Each panel has a one-column border on either side.
		preview := MatchesRegexp("^pager [0-9]+ 58$")
		focused := MatchesRegexp("^pager [0-9]+ 118$")

		t.Views().Files().Focus().NavigateToLine(Contains("a"))
		t.Views().Main().TopLines(preview).ContainsLines(Equals("+modified a"))
		t.Views().Files().Press(keys.Universal.FocusMainView)
		t.Views().Main().IsFocused().TopLines(focused).PressEscape()

		t.Views().Files().NavigateToLine(Contains("b"))
		t.Views().Main().TopLines(preview).ContainsLines(Equals("+modified b"))
		t.Views().Files().Press(keys.Universal.FocusMainView)
		t.Views().Main().IsFocused().TopLines(focused).ContainsLines(Equals("+modified b")).PressEscape()

		t.Views().Commits().Focus()
		t.Views().Main().TopLines(preview).ContainsLines(Equals("+initial b"))
		t.Views().Commits().Press(keys.Universal.FocusMainView)
		t.Views().Main().IsFocused().TopLines(focused).ContainsLines(Equals("+initial b"))
	},
})
