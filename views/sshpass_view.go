package views

import (
	"gsh/command"
	"gsh/common"
	"gsh/config"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func EditSshPassConfigView(commandInfo *command.CommandInfo) *common.DoView {
	fieldWidth := 40
	form := tview.NewForm().SetButtonsAlign(tview.AlignCenter)
	//	addLabelLine(form, "This action will create a hidden file with your password.", fieldWidth, "")
	addLabelArea(form, "", fieldWidth, 4, "This action will create a hidden file with your password.")

	doView := CreateViewWithForm("Edit sshpass", form, 50, 10)
	doView.GetChildForm().SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			command.PopCommandAndSetFocusToPreviousCommandView()
			//			func GetAbout(_ *command.CommandInfo) common.DoView {
		}
		return event
	})

	form.AddButton("Create", func() {
		ShowLoginDialog(common.Application, doView, "", func(user, password string) {
			config.Username = user
			config.Password = password
			command.ExecuteCommand()
		}, func() {
			config.Username = ""
			config.Password = ""
			command.PopCommandAndSetFocusToPreviousCommandView()
			//			common.Application.SetRoot(doView.View, false).SetFocus(doView.Table)
		})
		//command.PopCommandAndSetFocusToPreviousCommandView()
	})
	form.AddButton("Close", func() {
		command.PopCommandAndSetFocusToPreviousCommandView()
	})

	return doView
}
