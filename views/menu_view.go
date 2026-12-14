package views

import (
	"gsh/command"
	"gsh/common"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const logo = "  ___________ __\n / ___/ __/ // /\n/ (_ /\\ \\/ _  /\n\\___/___/_//_/\n"

func GetSubMenu(commandInfo *command.CommandInfo) *common.DoView {
	table := tview.NewTable().SetFixed(1, 1)
	table.Clear()
	row := 0
	menuCommands := commandInfo.SubCommands //command.GetSubCommands(commandInfo.Command)
	selectedRow := 0
	for _, subCommandInfo := range menuCommands {
		table.SetCell(row, 0, tview.NewTableCell(subCommandInfo.Command).SetTextColor(tcell.ColorYellow).SetSelectable(true))
		if commandInfo.IsValue() && commandInfo.Value == subCommandInfo.Command {
			selectedRow = row
		}
		row++
	}
	selectRow := func() {
		table.SetBorders(false).
			SetSelectable(true, false).
			SetSeparator(' ')
	}
	table.SetBorders(false).
		SetSelectable(true, false).
		SetSeparator(' ')
	selectRow()
	table.Select(selectedRow, 0).
		SetRect(0, 0, 20, 10)
	common.Application.SetFocus(table)

	title := " " + commandInfo.Command + " "
	formItem := tview.NewTextView().
		SetTextAlign(tview.AlignCenter).
		SetTextColor(tcell.ColorYellow).
		SetText(logo + title)
	width := 30
	height := table.GetRowCount()
	centerView := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(formItem, 5, 0, false).
		AddItem(table, height, 0, true)
	centerView.SetBorder(true)
	var mainView tview.Primitive
	mainView = tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(centerView, height+7, 1, true).
			AddItem(nil, 0, 1, false), width, 1, true).
		AddItem(nil, 0, 1, false)
	doView := common.CreateWithTable(title, &mainView, table)
	doView.GetChildTable().SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEnter {
			row, _ := doView.GetChildTable().GetSelection()
			selected := strings.ToLower(doView.GetChildTable().GetCell(row, 0).Text)
			commandInfo.Value = selected
			nextCommandInfo := command.FindCommandInfoInList(selected, menuCommands)
			command.PushCommand(nextCommandInfo)
			if nextCommandInfo.SelectionView == nil {
				command.ExecuteCommand()
			} else {
				command.DisplayFromCommand(nextCommandInfo)
			}
		} else if event.Key() == tcell.KeyEscape {
			if command.GetLastCommand().Command == command.CMD_MENU {
				command.TerminateApp()
			} else {
				command.PopCommandAndSetFocusToPreviousCommandView()
			}
		} else if event.Rune() == 'q' {
			command.TerminateApp()
		}
		return event
	})
	return doView
}
