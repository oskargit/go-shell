package views

import (
	"gsh/command"
	"gsh/common"
	"gsh/config"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func GetAbout(_ *command.CommandInfo) *common.DoView {
	fieldWidth := 30
	description := config.Description
	fieldDescriptionHeight := utf8.RuneCountInString(description)/fieldWidth + 2
	form := tview.NewForm().SetButtonsAlign(tview.AlignCenter)
	addLabelLine(form, "Application", fieldWidth, config.ApplicationName)
	addLabelArea(form, "Description", fieldWidth, fieldDescriptionHeight, config.Description)
	addLabelLine(form, "Version", fieldWidth, config.Version)
	addLabelLine(form, "Built on", fieldWidth, config.BuiltOn)
	addLabelLine(form, "Author", fieldWidth, config.Author)
	form.AddButton("Close", func() {
		command.PopCommandAndSetFocusToPreviousCommandView()
	})
	viewWidth := 15 + fieldWidth
	viewHeight := (form.GetFormItemCount()+form.GetButtonCount())*2 + fieldDescriptionHeight + 2
	doView := CreateViewWithForm("About", form, viewWidth, viewHeight)
	doView.GetChildForm().SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			command.PopCommandAndSetFocusToPreviousCommandView()
		} else if event.Rune() == 'q' {
			command.TerminateApp()
		}
		return event
	})
	return doView
}
