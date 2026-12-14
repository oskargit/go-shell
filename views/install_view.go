package views

import (
	"gsh/command"
	"gsh/common"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func GetInstallView(commandInfo *command.CommandInfo) *common.DoView {
	fieldWidth := 40
	labelWidth := 25
	installDirs := common.GetInstallDirs()
	paths := []string{installDirs.SystemDir + " (system folder)", installDirs.UserDir + " (user folder)", "(custom folder)"}
	var selectedDir string
	var selectedIndex int
	var editItem tview.FormItem
	//var statusItem tview.FormItem
	form := tview.NewForm().
		AddDropDown("Install folder", paths, 0, func(dir string, index int) {
			selectedDir = dir
			selectedIndex = index
			if editItem != nil {
				if index == 2 {
					editItem.SetDisabled(false)
				} else {
					editItem.SetDisabled(true)
				}
			}
		})
	form.AddInputField("", "", fieldWidth, nil, func(text string) {
		selectedDir = text
	})
	editItem = form.GetFormItem(form.GetFormItemCount() - 1).
		SetDisabled(true)

	form.AddButton("Install", func() {
		if selectedIndex == 0 {
			command.SetValueOnLastCommand(installDirs.SystemDir)
		} else if selectedIndex == 1 {
			command.SetValueOnLastCommand(installDirs.UserDir)
		} else {
			command.SetValueOnLastCommand(selectedDir)
		}
		command.ExecuteCommand()
	}).
		AddButton("Cancel", func() {
			command.PopCommandAndSetFocusToPreviousCommandView()
		}).
		SetButtonsAlign(tview.AlignCenter)

	form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			command.PopCommandAndSetFocusToPreviousCommandView()
		} else if event.Rune() == 'q' {
			command.TerminateApp()
		}
		return event
	})
	viewWidth := labelWidth + fieldWidth + 5
	viewHeight := (form.GetFormItemCount()+form.GetButtonCount())*2 + 2
	doView := CreateViewWithForm(" "+commandInfo.Command+" ", form, viewWidth, viewHeight)
	return doView
}
