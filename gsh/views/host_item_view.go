package views

import (
	"fmt"
	"gsh/command"
	"gsh/common"
	"gsh/config"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const HOST_GROUP_ALL = "(All)"
const HOST_GROUP_NEW = "(New)"
const HOST_GROUP_SEP = " " //"- - - - - - -"
type ViewType uint

const (
	ViewTypeUnknown ViewType = 0
	ViewTypeGoto    ViewType = 1
	ViewTypeEdit    ViewType = 2
	ViewTypeImport  ViewType = 3
)

var activeGroup = HOST_GROUP_ALL
var hostGroupInClipboard *config.HostGroup
var filterByHost string = ""

func GetHostItemViewForGoto(commandInfo *command.CommandInfo) *common.DoView {
	return createHostItemView(commandInfo.Command, ViewTypeGoto)
}

func GetHostItemViewForEdit(commandInfo *command.CommandInfo) *common.DoView {
	activeGroup = commandInfo.Value
	return createHostItemView(commandInfo.Command, ViewTypeEdit)
}

func GetHostItemViewForImport(commandInfo *command.CommandInfo) *common.DoView {
	return createHostItemView(commandInfo.Command, ViewTypeImport)
}

func createHostItemView(title string, viewType ViewType) *common.DoView {
	var hostInClipboard *config.HostItem = nil
	var commandBarText string
	keysEnabled := make(map[rune]bool)
	switch viewType {
	case ViewTypeGoto:
		commandBarText = "a=Add, e=Edit, d=Delete, g=Group, f=Filter, c=Copy, v=Paste, i=Import group, r=Refresh, q=Quit, esc=Back, enter=Jump to selected host."
		keysEnabled = map[rune]bool{'a': true, 'e': true, 'd': true, 'g': true, 'f': true, 'c': true, 'v': true, 'i': true, 'r': true, 'q': true, int32(tcell.KeyEscape): true, int32(tcell.KeyCR): true}
		break
	case ViewTypeEdit:
		commandBarText = "a=Add, e=Edit, d=Delete, f=Filter, c=Copy, v=Paste, r=Refresh, q=Quit, esc=Back."
		keysEnabled = map[rune]bool{'a': true, 'e': true, 'd': true, 'f': true, 'c': true, 'v': true, 'r': true, 'q': true, int32(tcell.KeyEscape): true}
		break
	case ViewTypeImport:
		commandBarText = "g=Group, f=Filter, r=Refresh, q=Quit, esc=Back, enter=Select file from selected host."
		keysEnabled = map[rune]bool{'g': true, 'f': true, 'r': true, 'q': true, int32(tcell.KeyEscape): true, int32(tcell.KeyCR): true}
		break
	default:
		commandBarText = "q=Quit, esc=Back."
		keysEnabled = map[rune]bool{'q': true, int32(tcell.KeyEscape): true}
	}

	doView := common.CreateMainView(tview.NewTable(), nil, " "+title+" ", commandBarText)
	table := doView.GetChildTable()
	table.SetFixed(1, 1)
	drawHostItemTable(doView, activeGroup)
	table.SetSelectionChangedFunc(func(row, column int) {
		var host = getHostAtSelection(table)
		doView.MessageBar.SetText("Host " + host.Name + " selected.")
	})
	table.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if !keysEnabled[event.Rune()] && !keysEnabled[int32(event.Key())] {
			return event
		}
		if event.Key() == tcell.KeyEnter {
			host := getHostAtSelection(table)
			var dest string
			if strings.TrimSpace(host.User) != "" {
				dest = strings.TrimSpace(host.User) + "@"
			}
			dest += strings.TrimSpace(host.Name)
			command.SetValueAndHostOnLastCommand(dest, host)
			command.ExecuteCommand()
			return event
		} else if event.Rune() == 'r' {
			drawHostItemTable(doView, activeGroup)
		} else if event.Rune() == 'g' {
			displayTableByGroup(doView)
		} else if event.Rune() == 'f' {
			displayTableByFilter(doView)
		} else if event.Rune() == 'c' {
			hostInClipboard = getHostAtSelection(table)
		} else if event.Rune() == 'v' && hostInClipboard != nil {
			rowSelected, _ := table.GetSelection()
			hostCopy := hostInClipboard.Clone()
			newDescription, err := common.FindNextAvailableName(hostCopy.Group.HostDescriptions(), hostCopy.Description, " (copy %d)")
			if err != nil {
			}
			hostCopy.Id = config.FindNextId()
			hostCopy.Description = newDescription
			hostCopy.Group.Hosts = append(hostCopy.Group.Hosts, &hostCopy)
			addRow(table, &hostCopy, rowSelected)
			config.SaveHostGroup(hostCopy.Group)
			drawHostItemTable(doView, activeGroup)
		} else if event.Rune() == 'd' {
			hostToDelete := getHostAtSelection(table)
			showDeleteDialog(common.Application, doView, hostToDelete)
		} else if event.Rune() == 'e' {
			var host = getHostAtSelection(table)
			showEditHostDialog(doView, host)
		} else if event.Rune() == 'a' {
			var host = &config.HostItem{}
			host.Id = config.FindNextId()
			showEditHostDialog(doView, host)
		} else if event.Rune() == 'i' {
			setupImportHostGroupSeletionView(doView, drawHostItemTable)
		} else if event.Rune() == 'q' {
			command.TerminateApp()
		} else if event.Key() == tcell.KeyEscape {
			command.DisplayFromCommand(command.PopCommand())
		}
		return event
	})
	selectRow := func() {
		table.SetBorders(false).
			SetSelectable(true, false).
			SetSeparator(' ')
	}
	selectRow()
	table.Select(1, 0)
	common.Application.SetFocus(table)
	return doView
}

/*
func selectAndProcessImport(event *tcell.EventKey, selectedResource string, doView *common.DoView) {
	var isCloseWindow = false
	if event.Key() == tcell.KeyEnter {
		isCloseWindow = true
	} else if event.Key() == tcell.KeyEscape {
		isCloseWindow = true
	}
	if isCloseWindow {
		doView.MessageBar.SetText("Got resource:" + selectedResource)
		command.DisplayFromDoView(doView)
	}
}
*/

func showEditHostDialog(doViewParent *common.DoView, host *config.HostItem) {
	orginalHostGroup := host.Group
	groups := config.GetHostGroupNames()
	groupIndex := 0
	for i, groupName := range groups {
		if host.Group == nil {
			host.Group = config.GetHostGroupByName(groupName)
			groupIndex = i
			break
		} else if groupName == host.Group.Name {
			groupIndex = i
			break
		}
	}
	selectedGroupName := ""
	form := tview.NewForm().
		SetButtonsAlign(tview.AlignCenter).
		AddInputField("id", strconv.Itoa(int(host.Id)), 5, nil, nil).
		AddInputField("Name", host.Name, 60, nil, func(text string) {
			host.Name = text
		}).
		AddInputField("User", host.User, 30, nil, func(text string) {
			host.User = text
		}).
		AddDropDown("Group", groups, groupIndex, func(groupName string, index int) {
			selectedGroupName = groupName
		}).
		AddInputField("Description", host.Description, 40, nil, func(text string) {
			host.Description = text
		}).
		//AddInputField("Sudoer", host.Sudoer, 30, nil, func(text string) {
		//	host.Sudoer = text
		//}).
		AddInputField("Command", host.Command, 40, nil, func(text string) {
			if text == "" || strings.TrimSpace(text) == "" {
				host.Command = "ssh"
			} else {
				host.Command = text
			}
		}).
		AddInputField("Pre-command", host.PreCommand, 30, nil, func(text string) {
			host.PreCommand = text
		}).
		AddCheckbox("Use sshpass", host.UseSshPass, func(checked bool) {
			host.UseSshPass = checked
		}).
		AddButton("Save", func() {
			updateRow(doViewParent.GetChildTable(), host, selectedGroupName)
			if orginalHostGroup != nil && host.Group.Name != orginalHostGroup.Name {
				orginalHostGroup.RemoveHost(host)
				config.GetHostGroup(selectedGroupName).AddHost(host)
				config.SaveHostGroup(orginalHostGroup)
			}
			host.Group.AddHost(host)
			config.SaveHostGroup(host.Group)
			drawHostItemTable(doViewParent, activeGroup)
			common.Application.SetRoot(*doViewParent.GetMainView(), true).SetFocus(doViewParent.GetFocusView())
		}).
		AddButton("Cancel", func() {
			common.Application.SetRoot(*doViewParent.GetMainView(), true).SetFocus(doViewParent.GetFocusView())
		})
	form.GetFormItemByLabel("id").(*tview.InputField).
		SetFieldBackgroundColor(tview.Styles.PrimitiveBackgroundColor).
		SetFieldTextColor(tview.Styles.PrimitiveBackgroundColor).SetDisabled(true)
	form.SetBorder(true).SetTitle("Edit HostItem")
	form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			common.Application.SetRoot(*doViewParent.GetMainView(), true).SetFocus(doViewParent.GetFocusView())
		}
		return event
	})
	pages := tview.NewPages().
		AddPage("background", *doViewParent.GetMainView(), true, true).
		AddPage("modal", *CreateModal(form, 80, 22), true, true)
	doViewParent.GetChildTable().Blur()
	common.Application.SetRoot(pages, true).SetFocus(form)
	//if err := common.Application.SetRoot(pages, true).Run(); err != nil {
	//	panic(err)
	//}
}

func showEditHostGroupDialog(parentView *tview.Primitive, doView *common.DoView, hostGroup *config.HostGroup) {
	var isNew = false
	var hostGroupNameOld = ""
	var errorMessage = ""
	var formTitle string
	if hostGroup == nil {
		hostGroup = &config.HostGroup{}
		isNew = true
		formTitle = "New HostItem Group"
	} else {
		hostGroupNameOld = hostGroup.Name
		formTitle = "Edit HostItem Group"
	}
	form := tview.NewForm().
		SetButtonsAlign(tview.AlignCenter)
	setupFieldsForEditHostGroup(hostGroup, errorMessage, form)
	form.
		AddButton("Save", func() {
			hostGroup.Name = strings.TrimSpace(hostGroup.Name)
			if hostGroup.Name == "" {
				errorMessage = "HostItem group name cannot be empty"
			} else if hostGroup.Name == HOST_GROUP_ALL || hostGroup.Name == HOST_GROUP_NEW || hostGroup.Name == HOST_GROUP_SEP {
				errorMessage = fmt.Sprintf("HostItem group name cannot be named '%s', '%s' or '%s'", HOST_GROUP_ALL, HOST_GROUP_NEW, HOST_GROUP_SEP)
			} else if hostGroup.Name != hostGroupNameOld && config.ContainsHostGroup(hostGroup.Name) {
				errorMessage = fmt.Sprintf("HostItem group name '%s' already exists", hostGroup.Name)
			} else if common.ContainsSpace(hostGroup.Name) {
				errorMessage = fmt.Sprintf("HostItem group name '%s' cannot contain spaces.", hostGroup.Name)
			} else if common.ContainsSpecialASCII(hostGroup.Name) {
				errorMessage = fmt.Sprintf("HostItem group name '%s' contains characters not allowed.", hostGroup.Name)
			} else {
				errorMessage = ""
			}
			if errorMessage != "" {
				setupFieldsForEditHostGroup(hostGroup, errorMessage, form)
			} else {
				if !isNew && hostGroup.Name != hostGroupNameOld {
					message := fmt.Sprintf("Renaming HostItem group '%s' to '%s'", hostGroupNameOld, hostGroup.Name)
					ShowYesNoDialog(common.Application, doView, "Rename group", message, func() {
						config.SaveHostGroup(hostGroup)
						config.DeleteHostGroupByName(hostGroupNameOld)
						config.LoadHostGroups()
						redrawSelectHostGroupView(doView.GetChildTable(), false, false)
						common.Application.SetRoot(*parentView, true).SetFocus(doView.GetFocusView())
					}, func() {
						setupFieldsForEditHostGroup(hostGroup, "Rename of group canceled.", form)
					})
				} else {
					config.SaveHostGroup(hostGroup)
					config.LoadHostGroups()
					redrawSelectHostGroupView(doView.GetChildTable(), false, false)
					common.Application.SetRoot(*parentView, true).SetFocus(doView.GetFocusView())
				}
			}

		}).
		AddButton("Cancel", func() {
			common.Application.SetRoot(*doView.GetMainView(), true).SetFocus(doView.GetFocusView())
		}).
		SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
			if event.Key() == tcell.KeyEscape {
				common.Application.SetRoot(*doView.GetMainView(), true).SetFocus(doView.GetFocusView())
			}
			return event
		})
	form.
		SetBorder(true).
		SetTitle(formTitle)
	pages := tview.NewPages().
		AddPage("background", *doView.GetMainView(), true, true).
		AddPage("modal", *CreateModal(form, 80, 17), true, true)
	doView.GetChildTable().Blur()
	common.Application.SetRoot(pages, true).SetFocus(form)
	//if err := common.Application.SetRoot(pages, true).Run(); err != nil {
	//	panic(err)
	//}
}

func setupFieldsForEditHostGroup(hostGroup *config.HostGroup, errorMessage string, form *tview.Form) {
	form.Clear(false)
	form.
		AddInputField("Name", hostGroup.Name, 60, nil, func(text string) {
			hostGroup.Name = text
			if hostGroup.Description == "" {
				hostGroup.Description = hostGroup.Name
			}
		}).
		AddInputField("Description", hostGroup.Description, 60, nil, func(text string) {
			hostGroup.Description = text
		}).
		AddInputField("User", hostGroup.User, 60, nil, func(text string) {
			hostGroup.User = text
		}).
		AddInputField("Pre-command", hostGroup.PreCommand, 60, nil, func(text string) {
			hostGroup.PreCommand = text
		}).
		AddCheckbox("Use sshpass", hostGroup.UseSshPass, func(checked bool) {
			hostGroup.UseSshPass = checked
		}).
		AddInputField("Error", errorMessage, 60, nil, nil)
	form.GetFormItemByLabel("Error").(*tview.InputField).
		SetFieldBackgroundColor(tview.Styles.PrimitiveBackgroundColor).
		SetFieldTextColor(tview.Styles.PrimitiveBackgroundColor).SetDisabled(true)
}

func displayTableByGroup(doView *common.DoView) {
	groupTable := tview.NewTable()
	var parentView tview.Primitive = tview.NewFlex()
	initSelectHostGroupView(groupTable, "Select Group", true, true, func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEnter {
			selectedGroupName := getSelectedHostGroup(groupTable)
			if selectedGroupName == HOST_GROUP_NEW {
				showEditHostGroupDialog(&parentView, doView, nil)
			} else if selectedGroupName != HOST_GROUP_SEP {
				activeGroup = selectedGroupName
				common.SetSubtitle(*doView, activeGroup)
			}
			drawHostItemTable(doView, activeGroup)
			common.Application.SetRoot(*doView.GetMainView(), true).SetFocus(doView.GetFocusView())
		} else if event.Key() == tcell.KeyEscape {
			common.Application.SetRoot(*doView.GetMainView(), true).SetFocus(doView.GetFocusView())
		}
		return event
	})
	modalHeight := common.MinOfInt(15, groupTable.GetRowCount()+2)
	groupTable.SetBorders(false).
		SetSelectable(true, false).
		SetSeparator(' ')
	groupTable.SetBorder(true).SetTitle("Select Group")
	pages := tview.NewPages().
		AddPage("background", *doView.GetMainView(), true, true).
		AddPage("modal", *CreateModal(groupTable, 30, modalHeight), true, true)
	doView.GetChildTable().Blur()
	common.Application.SetRoot(pages, true).SetFocus(groupTable)
}

func getSelectedHostGroup(table *tview.Table) string {
	row, _ := table.GetSelection()
	groupName := table.GetCell(row, 0).Text
	return groupName
}

func displayTableByFilter(doView *common.DoView) {
	ShowEnterTextDialog(common.Application, doView, "Filter by hostname", "Host", filterByHost, func(selectedValue string) {
		filterByHost = selectedValue
		drawHostItemTable(doView, activeGroup)
		common.Application.SetRoot(*doView.GetMainView(), true).SetFocus(doView.GetFocusView())
	}, func() {
		filterByHost = ""
		drawHostItemTable(doView, activeGroup)
		common.Application.SetRoot(*doView.GetMainView(), true).SetFocus(doView.GetFocusView())
	})
}

func deleteRow(table *tview.Table, host *config.HostItem) {
	for row := 1; row < table.GetRowCount(); row++ {
		id, _ := strconv.Atoi(table.GetCell(row, 0).Text)
		if id == host.Id {
			table.RemoveRow(row)
			config.DeleteHost(host)
			break
		}
	}
}

func getHostAtSelection(table *tview.Table) *config.HostItem {
	var host *config.HostItem
	selectedRow, _ := table.GetSelection()
	id, _ := strconv.Atoi(table.GetCell(selectedRow, 0).Text)
	host = config.GetHost(id)
	return host
}

func getGroupAtSelection(table *tview.Table) *config.HostGroup {
	selectedRow, _ := table.GetSelection()
	name := table.GetCell(selectedRow, 0).Text
	group := config.GetHostGroup(name)
	return group
}

func findRow(table *tview.Table, host *config.HostItem) int {
	for row := 1; row < table.GetRowCount(); row++ {
		id, _ := strconv.Atoi(table.GetCell(row, 0).Text)
		if id == host.Id {
			return row
		}
	}
	return -1
}

func updateRow(table *tview.Table, host *config.HostItem, selectedGroupName string) {
	if selectedGroupName != "" {
		host.Group = config.GetHostGroupByName(selectedGroupName)
	}
	var rowFound = findRow(table, host)
	if rowFound == -1 {
		rowFound = table.GetRowCount() + 1
		addRow(table, host, rowFound)
	} else {
		setRow(table, host, rowFound)
	}
}

func addRow(table *tview.Table, host *config.HostItem, row int) {
	table.SetCell(row, 0, tview.NewTableCell(strconv.Itoa(host.Id)).SetAlign(tview.AlignLeft).SetTextColor(tcell.ColorDarkCyan))
	table.SetCell(row, 1, tview.NewTableCell(host.Name).SetAlign(tview.AlignLeft))
	table.SetCell(row, 2, tview.NewTableCell(host.User).SetAlign(tview.AlignLeft))
	table.SetCell(row, 3, tview.NewTableCell(host.Group.Name).SetAlign(tview.AlignLeft))
	table.SetCell(row, 4, tview.NewTableCell(host.Description).SetAlign(tview.AlignLeft).SetExpansion(1))
}

func setRow(table *tview.Table, host *config.HostItem, row int) {
	table.GetCell(row, 0).SetText(strconv.Itoa(host.Id))
	table.GetCell(row, 1).SetText(host.Name)
	table.GetCell(row, 2).SetText(host.User)
	table.GetCell(row, 3).SetText(host.Group.Name)
	table.GetCell(row, 4).SetText(host.Description)
}

func drawHostItemTable(doView *common.DoView, groupName string) {
	table := doView.GetChildTable()
	table.Clear()
	table.SetBorder(true) //.SetTitle("Go2 some place")
	table.SetCell(0, 0, tview.NewTableCell("Nr.").SetTextColor(tcell.ColorYellow).SetSelectable(false))
	table.SetCell(0, 1, tview.NewTableCell("HostItem.").SetTextColor(tcell.ColorYellow).SetSelectable(false))
	table.SetCell(0, 2, tview.NewTableCell("User.").SetTextColor(tcell.ColorYellow).SetSelectable(false))
	table.SetCell(0, 3, tview.NewTableCell("Group.").SetTextColor(tcell.ColorYellow).SetSelectable(false))
	table.SetCell(0, 4, tview.NewTableCell("Description.").SetTextColor(tcell.ColorYellow).SetSelectable(false))
	row2 := 1
	for _, host := range config.GetHosts() {
		if groupName == HOST_GROUP_ALL || host.Group.Name == groupName {
			if filterByHost == "" || strings.Contains(host.Name, filterByHost) {
				table.SetCell(row2, 0, tview.NewTableCell(strconv.Itoa(host.Id)).SetAlign(tview.AlignLeft).SetTextColor(tcell.ColorDarkCyan))
				table.SetCell(row2, 1, tview.NewTableCell(host.Name).SetAlign(tview.AlignLeft))
				table.SetCell(row2, 2, tview.NewTableCell(host.User).SetAlign(tview.AlignLeft))
				table.SetCell(row2, 3, tview.NewTableCell(host.Group.Name).SetAlign(tview.AlignLeft))
				table.SetCell(row2, 4, tview.NewTableCell(host.Description).SetAlign(tview.AlignLeft).SetExpansion(1))
				row2++
			}
		}
	}
	if filterByHost != "" {
		common.SetSubtitle(*doView, " group="+groupName+" filter="+filterByHost+" ")
	} else {
		common.SetSubtitle(*doView, " group="+groupName+" ")
	}
}

func showDeleteDialog(app *tview.Application, doView *common.DoView, host *config.HostItem) {
	table := doView.GetChildTable()
	form := tview.NewForm().
		SetButtonsAlign(tview.AlignCenter).
		AddTextView("id", strconv.Itoa(host.Id), 20, 1, true, false).
		AddTextView("Name", host.Name, 30, 1, true, false).
		AddTextView("User", host.User, 30, 1, true, false).
		AddTextView("Group", host.Group.Name, 30, 1, true, false).
		AddTextView("Description", host.Description, 30, 1, true, false).
		AddButton("Delete", func() {
			deleteRow(table, host)
			config.SaveHostGroup(host.Group)
			drawHostItemTable(doView, activeGroup)
			doView.MessageBar.SetText("Host " + host.Name + " deleted.")
			common.Application.SetRoot(*doView.GetMainView(), true).SetFocus(doView.GetFocusView())
		}).
		AddButton("Cancel", func() {
			common.Application.SetRoot(*doView.GetMainView(), true).SetFocus(doView.GetFocusView())
		})
	form.SetBorder(true).SetTitle("Edit HostItem")
	form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape || event.Rune() == 'q' {
			common.Application.SetRoot(*doView.GetMainView(), true).SetFocus(doView.GetFocusView())
		}
		return event
	})
	pages := tview.NewPages().
		AddPage("background", table, true, true).
		AddPage("modal", *CreateModal(form, 50, 13), true, true)
	app.SetRoot(pages, true).SetFocus(form)
	//if err := app.SetRoot(pages, true).Run(); err != nil {
	//	panic(err)
	//}
}

func SetFilterByHost(provided string) {
	filterByHost = provided
}
