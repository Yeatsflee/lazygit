package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CyclePagersInMainView = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Cycle pagers in the focused diff while preserving the branch sort shortcut",
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.Pagers = []config.PagingConfig{{}, {ExternalDiffCommand: "git --version"}}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file", "before\n").Commit("initial")
		shell.UpdateFile("file", "after\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		s := config.Keybinding{"s"}

		t.Views().Files().Focus().Press(keys.Universal.FocusMainView)
		t.Views().Main().IsFocused().Press(s)
		t.ExpectToast(Equals("Selected pager 2 of 2"))
		t.Views().Main().IsFocused().ContainsLines(Contains("git version ")).PressEscape()

		t.Views().Commits().Focus().Press(keys.Universal.FocusMainView)
		t.Views().Main().IsFocused().Press(s)
		t.ExpectToast(Equals("Selected pager 1 of 2"))
		t.Views().Main().IsFocused().ContainsLines(Equals("+before")).PressEscape()

		t.Views().Branches().Focus().Press(s)
		t.ExpectPopup().Menu().Title(Equals("Sort order")).Cancel()
	},
})
