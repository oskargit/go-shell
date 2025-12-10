package views

import (
	"gsh/command"
	"gsh/common"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const logo = "  ___________ __\n / ___/ __/ // /\n/ (_ /\\ \\/ _  /\n\\___/___/_//_/\n"

func GetSubMenu(commandInfo *command.CommandInfo) common.DoView {
	table := tview.NewTable().SetFixed(1, 1)
	table.Clear()
	table.SetBorder(true)
	row := 0
	menuCommands := command.GetSubCommands(commandInfo.Command)
	for _, subCommandInfo := range menuCommands {
		table.SetCell(row, 0, tview.NewTableCell(subCommandInfo.Command).SetTextColor(tcell.ColorYellow).SetSelectable(true))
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
	table.Select(0, 0).
		SetRect(0, 0, 20, 10)
	common.Application.SetFocus(table)

	doView := CreateView(" "+commandInfo.Command+" ", table, 30, 12)

	doView.Table.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEnter {
			row, _ := doView.Table.GetSelection()
			selected := strings.ToLower(doView.Table.GetCell(row, 0).Text)
			commandInfo := command.FindCommandInfoInList(selected, menuCommands)
			command.PushCommand(commandInfo)
			if commandInfo.SelectionView == nil {
				command.ExecuteCommand()
				//if len(commandInfo.SubCommands) == 1 {  // TODO this section needs to be refactored
				//	commandInfo = commandInfo.SubCommands[0]
				//	command.PushCommand(commandInfo)
				//	if commandInfo.SelectionView != nil {
				//		command.DisplayFromCommand(commandInfo)
				//	} else {
				//		command.ExecuteCommand()
				//	}
				//} else {
				//	command.ExecuteCommand()
				//}
			} else {
				command.DisplayFromCommand(commandInfo)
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

/*
Standard
  ____         ____  _          _ _
 / ___| ___   / ___|| |__   ___| | |
| |  _ / _ \  \___ \| '_ \ / _ \ | |
| |_| | (_) |  ___) | | | |  __/ | |
 \____|\___/  |____/|_| |_|\___|_|_|

small
  ___ ___ _  _
 / __/ __| || |
| (_ \__ \ __ |
 \___|___/_||_|

mall slant
  ___________ __
 / ___/ __/ // /
/ (_ /\ \/ _  /
\___/___/_//_/



Orge
Rectangles

lean
     _/_/_/    _/_/_/  _/    _/
  _/        _/        _/    _/
 _/  _/_/    _/_/    _/_/_/_/
_/    _/        _/  _/    _/
 _/_/_/  _/_/_/    _/    _/

block
_|_|_|    _|_|_|  _|    _|
_|        _|        _|    _|
_|  _|_|    _|_|    _|_|_|_|
_|    _|        _|  _|    _|
_|_|_|  _|_|_|    _|    _|


*/
