package controllers

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

type cyclePagersAction struct {
	c *ControllerCommon
}

func newCyclePagersBinding(c *ControllerCommon, opts types.KeybindingsOpts, keys config.Keybinding) *types.Binding {
	action := &cyclePagersAction{c: c}
	return &types.Binding{
		Keys:              opts.GetKeys(keys),
		Handler:           opts.Guards.NoPopupPanel(action.cyclePagers),
		GetDisabledReason: action.canCyclePagers,
		Description:       c.Tr.CyclePagers,
		Tooltip:           c.Tr.CyclePagersTooltip,
	}
}

func (self *cyclePagersAction) cyclePagers() error {
	self.c.State().GetPagerConfig().CyclePagers()
	currentSide := self.c.Context().CurrentSide()
	currentKey := self.c.Context().Current().GetKey()
	if currentSide.GetKey() == currentKey ||
		currentKey == context.NORMAL_MAIN_CONTEXT_KEY ||
		currentKey == context.NORMAL_SECONDARY_CONTEXT_KEY {
		currentSide.HandleRenderToMain()
	}

	current, total := self.c.State().GetPagerConfig().CurrentPagerIndex()
	self.c.Toast(fmt.Sprintf("Selected pager %d of %d", current+1, total))
	return nil
}

func (self *cyclePagersAction) canCyclePagers() *types.DisabledReason {
	_, total := self.c.State().GetPagerConfig().CurrentPagerIndex()
	if total <= 1 {
		return &types.DisabledReason{
			Text: self.c.Tr.CyclePagersDisabledReason,
		}
	}
	return nil
}
