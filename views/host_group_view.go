package views

import (
	"fmt"
	"gsh/command"
	"gsh/common"
	"gsh/config"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func GetSelectHostGroupViewForExport(commandInfo *command.CommandInfo) *common.DoView {
	doView := common.CreateMainView(tview.NewTable(), nil, " "+commandInfo.Command+" ", "esc=Back, enter=Import selected group, q=quit.")
	initSelectHostGroupView(doView.GetChildTable(), "Select Group", false, true, func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEnter {
			commandInfo.Value = getSelectedHostGroup(doView.GetChildTable())
			//GetUserAndPasswordForGroup(doView, commandInfo)
			command.ExecuteCommand()
		} else if event.Key() == tcell.KeyEscape {
			command.PopCommandAndSetFocusToPreviousCommandView()
		} else if event.Rune() == 'q' {
			command.TerminateApp()
		}
		return event
	})
	return doView
}

func GetUserAndPasswordDialogFromGroup(commandInfo *command.CommandInfo) *common.DoView {
	prevCommandInfo := commandInfo.GetPreviousCommand()
	hostGroupSelected := config.GetHostGroup(prevCommandInfo.Value)
	user := ""
	for i := 0; i < len(hostGroupSelected.Hosts); i++ {
		hostItem := hostGroupSelected.Hosts[i]
		if strings.TrimSpace(hostItem.User) != "" {
			user = hostItem.User
			break
		}
	}
	form := GetLoginForm(user, func(user, password string) {
		commandInfo.User = user
		commandInfo.Password = password
		command.ExecuteCommand()
	}, func() {
		commandInfo.User = ""
		commandInfo.Password = ""
		command.PopCommandAndSetFocusToPreviousCommandView()
	})
	viewWidth := 50
	viewHeight := 9
	doView := CreateViewWithForm("Enter login", form, viewWidth, viewHeight)
	return doView
}

func GetSelectHostGroupViewForImport(commandInfo *command.CommandInfo) *common.DoView {
	doView := common.CreateMainView(nil, tview.NewTreeView(), " "+commandInfo.Command+" ", "esc=Back, enter=Import selected group.")
	rootUrl, err := config.GetLocationRemoteHosts()
	if err != nil {
		doView.SetMessage("Error: " + err.Error())
	} else {
		setupArtifactTree(doView.GetChildTreeView(), doView.GetMessageBar(), rootUrl.String(), ".json", func(event *tcell.EventKey, selectedResource *url.URL) {
			if event.Key() == tcell.KeyEnter {
				hostGroupName := config.GetHostGroupNamesFromPath(selectedResource.String())
				if config.GroupExist(hostGroupName) {
					ShowYesNoDialog(common.Application, doView, "Import HostItem Group", fmt.Sprintf("Host group with name '%s' already exists. Overwrite ?", hostGroupName),
						func() {
							command.SetValueOnLastCommand(selectedResource.String())
							command.ExecuteCommand()
						}, func() {
							command.DisplayFromCommand(command.PopCommand())
						})
					return
				} else {
					command.SetValueOnLastCommand(selectedResource.String())
					command.ExecuteCommand()
				}
			} else if event.Rune() == 'q' {
				command.TerminateApp()
			} else if event.Key() == tcell.KeyEscape {
				command.DisplayFromCommand(command.PopCommand())
			}
		})
	}
	return doView
}

func setupImportHostGroupSeletionView(doView *common.DoView, drawTableFunc func(doView *common.DoView, groupName string)) {
	rootUrl, err := config.GetLocationRemoteHosts()
	if err != nil {
		doView.SetMessage("Error: " + err.Error())
	} else {
		if rootUrl.Scheme == "http" || rootUrl.Scheme == "https" {
			ShowAndSelectArtifact(common.Application, rootUrl, ".json", doView, func(event *tcell.EventKey, selectedResource *url.URL) {
				if event.Key() == tcell.KeyEnter {
					hostGroupName := config.GetHostGroupNamesFromPath(selectedResource.String())
					if config.GroupExist(hostGroupName) {
						ShowYesNoDialog(common.Application, doView, "Import HostItem Group", fmt.Sprintf("Host group with name '%s' already exists. Overwrite ?", hostGroupName),
							func() {
								doImportHostGroup(doView, selectedResource)
								drawTableFunc(doView, activeGroup)
								command.DisplayFromDoView(doView)
							}, func() {
								command.DisplayFromDoView(doView)
							})
						return
					} else {
						doImportHostGroup(doView, selectedResource)
						drawTableFunc(doView, activeGroup)
						command.DisplayFromDoView(doView)
					}
				} else if event.Key() == tcell.KeyEscape {
					command.DisplayFromDoView(doView)
				}
			})
		} else if rootUrl.Scheme == "file" {
			//				importedHosts, err := config.ImportHostsFromFile(url.Path)
		} else {
			doView.SetMessage("Unsupported URL scheme for import-hosts: " + rootUrl.Scheme)
		}
	}
}

func doImportHostGroup(doView *common.DoView, selectedResource *url.URL) {
	document, err := common.ImportResource(selectedResource)
	if err != nil {
		doView.SetMessage("Error importing hosts: " + err.Error())
		return
	}
	config.AddHostGroupAsBlob(document, selectedResource.String())
	doView.SetMessage("Resource:" + selectedResource.String() + " imported.")
}

func GetSelectHostGroupViewAndEdit(commandInfo *command.CommandInfo) *common.DoView {
	table := tview.NewTable()
	doView := common.CreateMainView(table, nil, " "+commandInfo.Command+" ", "esc=Back, a=add group e=edit group, h=edit hosts, d=delete, c=copy, v=paste, i=import, x=export, q=quit.")
	initSelectHostGroupView(doView.GetChildTable(), "Edit Group", false, false, func(event *tcell.EventKey) *tcell.EventKey {
		if event.Rune() == 'a' {
			//hostGroup := config.NewHostGroup()
			showEditHostGroupDialog(doView.GetMainView(), doView, nil)
		} else if event.Rune() == 'e' {
			selectedGroupName := getSelectedHostGroup(doView.GetChildTable())
			hostGroup := config.GetHostGroup(selectedGroupName)
			showEditHostGroupDialog(doView.GetMainView(), doView, hostGroup)
		} else if event.Rune() == 'd' {
			hostGroupToDelete := getGroupAtSelection(table)
			ShowYesNoDialog(common.Application, doView, "Delete HostItem Group", fmt.Sprintf("Are you sure you want to delete host group '%s'?", hostGroupToDelete.Name),
				func() {
					config.DeleteHostGroup(hostGroupToDelete)
					redrawSelectHostGroupView(table, false, false)
					common.Application.SetRoot(*doView.GetMainView(), true).SetFocus(doView.GetFocusView())
				}, func() {
					redrawSelectHostGroupView(table, false, false)
					common.Application.SetRoot(*doView.GetMainView(), true).SetFocus(doView.GetFocusView())
				})
		} else if event.Rune() == 'q' {
			command.TerminateApp()
		} else if event.Rune() == 'c' {
			selectedGroupName := getSelectedHostGroup(doView.GetChildTable())
			hostGroupInClipboard = config.GetHostGroup(selectedGroupName)
		} else if event.Rune() == 'v' {
			if hostGroupInClipboard != nil {
				newName, err := common.FindNextAvailableName(config.GetHostGroupNames(), hostGroupInClipboard.Name, "_copy_%d")
				if err == nil {
					clonedHostGroup := hostGroupInClipboard.Clone()
					clonedHostGroup.Name = newName
					config.AddHostGroup(clonedHostGroup)
					redrawSelectHostGroupView(table, false, false)
				} else {
					doView.SetMessage("Error while copying host group: " + err.Error())
				}
			}
		} else if event.Rune() == 'i' {
			setupImportHostGroupSeletionView(doView, func(doView *common.DoView, groupName string) {
				redrawSelectHostGroupView(table, false, false)
			})
		} else if event.Rune() == 'x' {
			selectedGroupName := getSelectedHostGroup(doView.GetChildTable())
			executeExportHostGroup(doView, selectedGroupName, func(doView *common.DoView, groupName string) {
				redrawSelectHostGroupView(table, false, false)
			})
		} else if event.Rune() == 'h' {
			showEditHostsInGroupView(doView) /*func(doView *common.DoView, groupName string) {
				redrawSelectHostGroupView(table, false, false)
			}*/
		} else if event.Key() == tcell.KeyEscape {
			command.PopCommandAndSetFocusToPreviousCommandView()
		}
		return event
	})
	return doView
}

func showEditHostsInGroupView(doView *common.DoView) {
	selectedGroupName := getSelectedHostGroup(doView.GetChildTable())
	newCommand := command.CreateCommand(command.CMD_HOST, command.CommandValueInput, GetHostItemViewForEdit, nil, nil)
	newCommand.Value = selectedGroupName
	command.PushCommand(newCommand)
	command.DisplayFromCommand(newCommand, "")
}

func executeExportHostGroup(doView *common.DoView, selectedGroupName string, redrawFunc func(doView *common.DoView, groupName string)) {
	exportUrl, err := config.GetLocationRemoteHosts()
	if err != nil {
		doView.SetMessage("Error exporting resource:" + err.Error())
		redrawFunc(doView, selectedGroupName)
		return
	}
	fileUrl, err := config.GetLocationLocalHost(selectedGroupName + ".json")
	exportUrl.Path = strings.TrimRight(exportUrl.Path, "/") + "/" + url.PathEscape(selectedGroupName) + ".json"
	if common.ResourceExist(exportUrl) {
		ShowYesNoDialog(common.Application, doView, "Export HostItem Group", fmt.Sprintf("Host group with name '%s' already exists remote. Overwrite ?", selectedGroupName),
			func() {
				err = common.DeleteResource(exportUrl)
				if err != nil {
					fmt.Println("ERROR:", err)
					os.Exit(1)
				}
				doExportHostGroup(doView, fileUrl, exportUrl)
				redrawFunc(doView, selectedGroupName)
			}, func() {
				redrawFunc(doView, selectedGroupName)
			})
	} else {
		doExportHostGroup(doView, fileUrl, exportUrl)
		redrawFunc(doView, selectedGroupName)
	}
}

func doExportHostGroup(doView *common.DoView, fileUrl *url.URL, exportUrl *url.URL) {
	blob, err := common.ReadFile(fileUrl.String())
	if err != nil {
		doView.SetMessage("Error when reading group file " + fileUrl.String() + "error " + err.Error())
		return
	}
	ShowLoginDialog(common.Application, doView, "", func(user, password string) {
		config.Username = user
		config.Password = password
		err = common.ExportResource(exportUrl, blob)
		if err != nil {
			doView.SetMessage("Error when exporting resource:" + err.Error())
		} else {
			doView.SetMessage("Resource:" + fileUrl.String() + " exported.")
		}
	}, func() {
		config.Username = ""
		config.Password = ""
		common.Application.SetRoot(*doView.GetMainView(), true).SetFocus(doView.GetFocusView())
	})
}

func initSelectHostGroupView(table *tview.Table, title string, includeAll, singleColumn bool, eventFunc func(event *tcell.EventKey) *tcell.EventKey) {
	table.Clear().
		SetFixed(1, 1).
		SetSelectable(true, false).
		SetSeparator(' ').
		SetTitle(title).
		SetBorder(true)
	table.SetInputCapture(eventFunc)
	redrawSelectHostGroupView(table, includeAll, singleColumn)
}

func redrawSelectHostGroupView(table *tview.Table, includeAll, singleColumn bool) {
	groups := config.GetHostGroups()
	sort.Slice(groups, func(i, j int) bool {
		return strings.ToLower(groups[i].Name) < strings.ToLower(groups[j].Name)
	})
	if includeAll {
		var allGroup = &config.HostGroup{}
		allGroup.Name = HOST_GROUP_ALL
		groups = append([]*config.HostGroup{allGroup}, groups...)
	}
	table.Clear().
		SetBorder(true)
	table.SetCell(0, 0, tview.NewTableCell("Name").SetTextColor(tcell.ColorYellow).SetSelectable(false))
	if !singleColumn {
		table.SetCell(0, 1, tview.NewTableCell("Description").SetTextColor(tcell.ColorYellow).SetSelectable(false))
		table.SetCell(0, 2, tview.NewTableCell("Command").SetTextColor(tcell.ColorYellow).SetSelectable(false))
		table.SetCell(0, 3, tview.NewTableCell("PreCommand").SetTextColor(tcell.ColorYellow).SetSelectable(false))
		table.SetCell(0, 4, tview.NewTableCell("User").SetTextColor(tcell.ColorYellow).SetSelectable(false))
		table.SetCell(0, 5, tview.NewTableCell("Hosts").SetTextColor(tcell.ColorYellow).SetSelectable(false))
		table.SetCell(0, 6, tview.NewTableCell("Use sshpass").SetTextColor(tcell.ColorYellow).SetSelectable(false))
	}

	for row, group := range groups {
		if group.Name == activeGroup {
			table.SetCell(row+1, 0, tview.NewTableCell(group.Name).SetAlign(tview.AlignLeft)).Select(row+1, 0)
		} else {
			table.SetCell(row+1, 0, tview.NewTableCell(group.Name).SetAlign(tview.AlignLeft))
		}
		if !singleColumn {
			table.SetCell(row+1, 1, tview.NewTableCell(group.Description).SetAlign(tview.AlignLeft))
			table.SetCell(row+1, 2, tview.NewTableCell(group.Command).SetAlign(tview.AlignLeft))
			table.SetCell(row+1, 3, tview.NewTableCell(group.PreCommand).SetAlign(tview.AlignLeft))
			table.SetCell(row+1, 4, tview.NewTableCell(group.User).SetAlign(tview.AlignLeft))
			table.SetCell(row+1, 5, tview.NewTableCell(strconv.Itoa(len(group.Hosts))).SetAlign(tview.AlignRight))
			table.SetCell(row+1, 6, tview.NewTableCell(strconv.FormatBool(group.UseSshPass)).SetAlign(tview.AlignRight))
		}
	}
}
