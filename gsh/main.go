package main

import (
	"fmt"
	"gsh/command"
	"gsh/common"
	"gsh/config"
	"gsh/views"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

var addRun = false
var addBrowse = false

func main() {
	common.InitApplication()
	command.GetEngine().
		SetRoot(command.CreateCommand(command.CMD_MENU, command.CommandValueMenu, views.GetSubMenu, nil, []*command.CommandInfo{})).
		Add(command.CreateCommand(command.CMD_GOTO, command.CommandValueInput, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
			command.CreateCommand(command.CMD_EXECUTE, command.CommandValueNone, nil, executeGoToCommand, nil),
		})).
		Add(command.CreateCommand(command.CMD_EXPORT, command.CommandValueMenu, views.GetSubMenu, nil, []*command.CommandInfo{
			command.CreateCommand(command.CMD_FILE, command.CommandValueInput, views.GetSelectFilesView, nil, []*command.CommandInfo{
				command.CreateCommand(command.CMD_TO, command.CommandValueInput, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
					command.CreateCommand(command.CMD_EXECUTE, command.CommandValueNone, nil, executeExportFileCommand, nil),
				}),
			}),
			command.CreateCommand(command.CMD_SSH_KEY, command.CommandValueMenu, views.GetSubMenu, nil, []*command.CommandInfo{
				command.CreateCommand(command.CMD_HOST, command.CommandValueInput, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
					command.CreateCommand(command.CMD_EXECUTE, command.CommandValueNone, nil, executeExportSshToHostItemCommand, nil),
				}),
				command.CreateCommand(command.OBJ_GROUP, command.CommandValueInput, views.GetSelectHostGroupViewForExport, nil, []*command.CommandInfo{
					command.CreateCommand(command.OBJ_CREDENTIALS, command.CommandValueInput, views.GetUserAndPasswordDialogFromGroup, nil, []*command.CommandInfo{
						command.CreateCommand(command.CMD_EXECUTE, command.CommandValueNone, nil, executeExportSshToHostGroupCommand, nil),
					}),
				}),
			}),
			//command.CreateCommand(command.CMD_SSH_KEY, true, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
			//	command.CreateCommand(command.CMD_EXECUTE, false, nil, executeSshConfCommand, nil),
			//}),
			command.CreateCommand(command.OBJ_GROUP, command.CommandValueInput, views.GetSelectHostGroupViewForExport, nil, []*command.CommandInfo{
				command.CreateCommand(command.CMD_EXECUTE, command.CommandValueNone, nil, executeExportGroupCommand, nil),
			}),
		}),
		).
		Add(command.CreateCommand(command.CMD_IMPORT, command.CommandValueMenu, views.GetSubMenu, nil, []*command.CommandInfo{
			command.CreateCommand(command.CMD_FROM, command.CommandValueInput, views.GetHostItemViewForImport, nil, []*command.CommandInfo{
				command.CreateCommand(command.CMD_FILE, command.CommandValueInput, views.GetSelectFilesView, nil, []*command.CommandInfo{
					command.CreateCommand(command.CMD_EXECUTE, command.CommandValueNone, nil, executeImportFileCommand, nil),
				}),
			}),
			command.CreateCommand(command.OBJ_GROUP, command.CommandValueInput, views.GetSelectHostGroupViewForImport, nil, []*command.CommandInfo{
				command.CreateCommand(command.CMD_EXECUTE, command.CommandValueNone, nil, executeImportGroupCommand, nil),
			}),
		}),
		).
		Add(command.CreateCommand(command.CMD_EDIT, command.CommandValueMenu, views.GetSubMenu, nil, []*command.CommandInfo{
			command.CreateCommand(command.OBJ_GROUP, command.CommandValueInput, views.GetSelectHostGroupViewAndEdit, nil, nil),
			command.CreateCommand(command.CMD_RUNTIME, command.CommandValueInput, views.GetRuntimeConfigView, nil, nil),
			command.CreateCommand(command.CMD_LOCATION, command.CommandValueInput, views.GetLocationConfigView, nil, []*command.CommandInfo{
				command.CreateCommand(command.CMD_EXECUTE, command.CommandValueNone, nil, executeEditLocationCommand, nil),
			}),
			command.CreateCommand(command.OBJ_SSHPASS, command.CommandValueMenu, views.GetSubMenu, nil, []*command.CommandInfo{
				command.CreateCommand(command.CMD_CREATE, command.CommandValueInput, views.EditSshPassConfigView, nil, nil),
				command.CreateCommand(command.CMD_EDIT, command.CommandValueInput, views.EditSshPassConfigView, nil, nil),
				command.CreateCommand(command.CMD_DELETE, command.CommandValueInput, views.EditSshPassConfigView, nil, nil),
			}),
		}),
		)

	if addRun {
		command.GetEngine().
			Add(command.CreateCommand(command.CMD_RUN, command.CommandValueMenu, views.GetSubMenu, nil, []*command.CommandInfo{
				command.CreateCommand(command.CMD_KIT_INSTALL, command.CommandValueInput, views.CreateArtifactView, nil, []*command.CommandInfo{
					command.CreateCommand(command.CMD_ON, command.CommandValueInput, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
						command.CreateCommand(command.CMD_EXECUTE, command.CommandValueNone, nil, executeInstallCommand, nil),
					}),
				}),
				command.CreateCommand(command.CMD_KIT_STARTUP, command.CommandValueInput, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
					command.CreateCommand(command.CMD_EXECUTE, command.CommandValueNone, nil, executeKitStartupCommand, nil),
				}),
				command.CreateCommand(command.CMD_KIT_SHUTDOWN, command.CommandValueInput, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
					command.CreateCommand(command.CMD_EXECUTE, command.CommandValueNone, nil, executeKitShutdownCommand, nil),
				}),
				command.CreateCommand(command.CMD_KIT_RECONFIGURE, command.CommandValueInput, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
					command.CreateCommand(command.CMD_EXECUTE, command.CommandValueNone, nil, executeKitRefonfigureCommand, nil),
				}),
			}),
			)
	}
	if addBrowse {
		command.GetEngine().Add(command.CreateCommand(command.CMD_BROWSE, command.CommandValueInput, nil, nil, []*command.CommandInfo{
			command.CreateCommand(command.OBJ_ARTIFACT, command.CommandValueNone, views.GetBrowseArtifactView, nil, nil),
		}),
		)
	}
	command.GetEngine().
		Add(command.CreateCommand(command.CMD_INSTALL, command.CommandValueMenu, views.GetSubMenu, nil, []*command.CommandInfo{
			command.CreateCommand(command.OBJ_THIS, command.CommandValueInput, views.GetInstallView, nil, []*command.CommandInfo{
				command.CreateCommand(command.CMD_EXECUTE, command.CommandValueNone, nil, executeInstallThisCommand, nil),
			}),
		})).
		Add(command.CreateCommand(command.CMD_SHOW, command.CommandValueMenu, views.GetSubMenu, nil, []*command.CommandInfo{
			command.CreateCommand(command.CMD_VERSION, command.CommandValueNone, nil, nil, []*command.CommandInfo{
				command.CreateCommand(command.CMD_EXECUTE, command.CommandValueNone, nil, executeVersionCommand, nil),
			}),
			command.CreateCommand(command.CMD_ABOUT, command.CommandValueInput, views.GetAbout, nil, nil),
		})).
		Add(command.CreateCommand(command.CMD_EXIT, command.CommandValueNone, nil, command.TerminateApp, nil))

	config.LoadConfig()
	args := os.Args[1:]
	command.ParseCommands(args)
	command.ExecuteCommand()
	return
}

func validateHostAndSelect(hostItemProvided string) (*config.HostItem, bool) {
	hostsFound := config.FindHostByFilter(hostItemProvided)
	if len(hostsFound) == 0 {
		println("HostItem '" + hostItemProvided + "'not found")
		command.DisplayFromCommand(command.GetLastCommand(), "HostItem '"+hostItemProvided+"' not found")
		return nil, true
	} else if len(hostsFound) > 1 {
		squashedHosts := make(map[string]*config.HostItem)
		for _, host := range hostsFound {
			host.GetHostAndPort()
			squashedHosts[host.GetHostNameWithUser()] = host
		}
		if len(squashedHosts) == 1 {
			for _, hostTorReturn := range squashedHosts {
				return hostTorReturn, false
			}
		}
		println("Multiple hosts found")
		views.SetFilterByHost(hostItemProvided)
		command.DisplayFromCommand(command.GetLastCommand(), "Multiple hosts found with "+hostItemProvided+" in its name.")
		return nil, true
	}
	return hostsFound[0], false
}

func executeGoToCommand() {
	var osCommand = []string{}
	toCommand := command.FindCommandInStack(command.CMD_GOTO)
	var hostToUse *config.HostItem = nil
	if toCommand.Host != nil {
		hostToUse = toCommand.Host
	} else {
		hostFound, isError := validateHostAndSelect(toCommand.Value)
		if isError {
			return
		}
		hostToUse = hostFound
	}
	if hostToUse.IsHttpPrefix() {
		osCommand = append(osCommand, config.GetRuntimePath("http"), hostToUse.Name)
	} else {
		// ssh user@host "echo password | sudo -S -u $USER command"
		host, port := hostToUse.GetHostAndPort()
		if hostToUse.User != "" {
			host = hostToUse.User + "@" + host
		}
		isPreCommandAdded := false
		if hostToUse.PreCommand != "" {
			osCommand = append(osCommand, config.GetRuntimePath("http"), hostToUse.Name)
		} else {
			if !isPreCommandAdded && hostToUse.Group.PreCommand != "" {
				osCommand = append(osCommand, config.GetRuntimePath(hostToUse.Group.PreCommand))
				isPreCommandAdded = true
			}
			if isPreCommandAdded {
				osCommand = append(osCommand, "ssh")
			} else {
				osCommand = append(osCommand, config.GetRuntimePath("ssh"))
			}
			if port != "" {
				osCommand = append(osCommand, "-p", port)
			}
			osCommand = append(osCommand, host)
		}
	}
	binary, lookErr := exec.LookPath(osCommand[0])
	if lookErr != nil {
		panic(lookErr)
	}
	common.Application.Stop()
	command.PrintCommand()
	command.PrintRawCommand2(osCommand)
	syscall.Exec(binary, osCommand, os.Environ()) // Terminates the current process and forks a new one
	os.Exit(0)
}

func executeExportFileCommand() {
	pathToFile := command.GetValueForCommand(command.CMD_FILE)
	var hostProvided = command.GetHostForCommand(command.CMD_TO)
	if hostProvided == nil {
		hostFound, isError := validateHostAndSelect(command.GetValueForCommand(command.CMD_TO))
		if isError {
			fmt.Println("Error:", isError)
			return
		}
		hostProvided = hostFound
	}
	destination := hostProvided.GetHostNameWithUserAndNoPort() + ":/tmp/"
	osCommandScp := append(hostProvided.GetScpCommand(), pathToFile, destination)
	osCommandSsh := append(hostProvided.GetSshCommand(), "chmod", "666", "/tmp/"+filepath.Base(pathToFile))
	common.Application.Stop()
	command.PrintCommand()
	osCommands := [][]string{osCommandScp, osCommandSsh}
	for _, osCommand := range osCommands {
		cmd := exec.Command(osCommand[0], osCommand[1:]...)
		command.PrintRawCommand(cmd)
		output, err := cmd.CombinedOutput()
		if err != nil {
			fmt.Println("Error:", err, "-", string(output))
			os.Exit(cmd.ProcessState.ExitCode())
		}
	}
	fmt.Println("Export of file " + destination + " finished successfully")
	os.Exit(0)
}

func executeImportFileCommand() {
	pathToFile := command.GetValueForCommand(command.CMD_FILE)
	hostProvided := command.GetValueForCommand(command.CMD_FROM)
	hostFound, isError := validateHostAndSelect(hostProvided)
	if isError {
		fmt.Println("Error:", isError)
		return
	}
	remotePath := hostFound.GetHostNameWithUser() + ":" + pathToFile
	destinationDir := "/tmp/"
	osCommandScp := append(hostFound.GetScpCommand(), remotePath, destinationDir)
	common.Application.Stop()
	command.PrintCommand()
	cmd := exec.Command(osCommandScp[0], osCommandScp[1:]...)
	command.PrintRawCommand(cmd)
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Println("Error:", err, "-", string(output))
		os.Exit(cmd.ProcessState.ExitCode())
	}
	fmt.Println("Import of file " + destinationDir + filepath.Base(pathToFile) + " finished successfully")
	os.Exit(0)
}

func validateHostGroupAndSelect(hostGroupProvided string) (*config.HostGroup, bool) {
	hostGroupFound := config.FindHostGroupByName(hostGroupProvided)
	if len(hostGroupFound) == 0 {
		println("Group '" + hostGroupProvided + "' not found")
		command.DisplayFromCommand(command.GetLastCommand(), "HostItem '"+hostGroupProvided+"' not found")
		return nil, true
	} else if len(hostGroupFound) > 1 {
		println("Multiple groups found")
		command.DisplayFromCommand(command.GetLastCommand(), "Multiple groups found with '"+hostGroupProvided+"' in its name.")
		return nil, true
	}
	return hostGroupFound[0], false
}

func executeExportSshToHostGroupCommand() {
	hostGroupProvided := command.GetValueForCommand(command.OBJ_GROUP)
	hostGroupFound, isError := validateHostGroupAndSelect(hostGroupProvided)
	if isError {
		return
	}
	executeSshExport(hostGroupFound.Hosts, true)
}

func executeExportSshToHostItemCommand() {
	hostNodeProvided := command.GetHostForCommand(command.CMD_HOST)
	hostFound, isError := validateHostAndSelect(hostNodeProvided.GetHostNameWithUser())
	if isError {
		return
	}
	executeSshExport([]*config.HostItem{hostFound}, false)
}

func executeSshExport(hostItems []*config.HostItem, useSshPass bool) {
	common.Application.Stop()
	command.PrintCommand()
	for _, hostFound := range hostItems {
		host, port := hostFound.GetHostAndPort()
		if hostFound.User != "" {
			host = hostFound.User + "@" + host
		}
		var osCommand = []string{}
		if hostFound.PreCommand != "" {
			osCommand = append(osCommand, config.GetRuntimePath(hostFound.PreCommand))
		} else if useSshPass {
			groupCommand := command.FindCommandInStack(command.OBJ_CREDENTIALS)
			if strings.TrimSpace(groupCommand.Password) == "" {
				println("        -> Warning: Password not specified for user " + hostFound.User + " skipping sshpass")
			} else {
				osCommand = append(osCommand, "/usr/bin/sshpass", "-p", groupCommand.Password)
			}
		}
		osCommand = append(osCommand, config.GetRuntimePath("ssh-copy-id"))
		if port != "" {
			osCommand = append(osCommand, "-p", port)
		}
		osCommand = append(osCommand, host)
		common.Application.Stop()
		cmd := exec.Command(osCommand[0], osCommand[1:]...)
		command.PrintRawCommand(cmd)
		output, err := cmd.CombinedOutput()
		if err != nil {
			fmt.Println("Error:", err, "-", string(output))
			os.Exit(cmd.ProcessState.ExitCode())
		}
	}
	fmt.Println("Command finished successfully")
	os.Exit(0)
}

//func executeSshConfCommand() {
//	command.PrintCommand()
//	hostProvided := command.GetValueForCommand(command.CMD_SSH_KEY)
//	hostFound, isError := validateHostAndSelect(hostProvided)
//	if isError {
//		return
//	}
//	host, port := hostFound.GetHostAndPort()
//	if hostFound.User != "" {
//		host = hostFound.User + "@" + host
//	}
//	var osCommand = []string{}
//	if hostFound.PreCommand != "" {
//		osCommand = append(osCommand, config.GetRuntimePath(hostFound.PreCommand))
//	}
//	osCommand = append(osCommand, config.GetRuntimePath("ssh-copy-id"))
//	if port != "" {
//		osCommand = append(osCommand, "-p", port)
//	}
//	osCommand = append(osCommand, host)
//	common.Application.Stop()
//	cmd := exec.Command(osCommand[0], osCommand[1:]...)
//	command.PrintRawCommand(cmd)
//	output, err := cmd.CombinedOutput()
//	if err != nil {
//		fmt.Println("Error:", err, "-", string(output))
//		os.Exit(cmd.ProcessState.ExitCode())
//	}
//	fmt.Println("Command finished successfully")
//	os.Exit(0)
//}

func executeRemoteScript(commandId string) {
	command.PrintCommand()
	var osCommand = []string{}
	hostInfo := command.GetHostForCommand(commandId)
	host, port := hostInfo.GetHostAndPort()
	if hostInfo.User != "" {
		host = hostInfo.User + "@" + host
	}
	script := config.GetScriptFromHostGroup(hostInfo, commandId) // Need to think this through better
	if hostInfo.PreCommand != "" {
		osCommand = append(osCommand, config.GetRuntimePath(hostInfo.PreCommand))
	}
	if hostInfo.Command != "" {
		osCommand = append(osCommand, config.GetRuntimePath(hostInfo.Command))
	} else {
		osCommand = append(osCommand, config.GetRuntimePath("ssh"))
	}
	osCommand = append(osCommand, host)
	if port != "" {
		osCommand = append(osCommand, "-p", port)
	}
	osCommand = append(osCommand, hostInfo.Command)
	osCommand = append(osCommand, script.Path)
	common.Application.Stop()
	binary, lookErr := exec.LookPath(osCommand[0])
	if lookErr != nil {
		panic(lookErr)
	}
	command.PrintRawCommand2(osCommand)
	syscall.Exec(binary, osCommand, os.Environ()) // Terminates the current process and forks a new one
	os.Exit(0)
}

func executeInstallCommand() {
	executeRemoteScript(command.CMD_KIT_INSTALL)
}
func executeKitStartupCommand() {
	executeRemoteScript(command.CMD_KIT_STARTUP)
}
func executeKitShutdownCommand() {
	executeRemoteScript(command.CMD_KIT_SHUTDOWN)
}
func executeKitRefonfigureCommand() {
	executeRemoteScript(command.CMD_KIT_RECONFIGURE)
}

func executeExportGroupCommand() {
	common.Application.Stop()
	exportUrl, err := config.GetLocationRemoteHosts()
	if err != nil {
		fmt.Println("ERROR:Unable to export ssh key. Remote host not specified. Reason:", err)
		os.Exit(1)
	}
	commandInfo := command.FindCommandInStack(command.OBJ_GROUP)
	selectedGroupName := commandInfo.Value // command.GetValueForCommand(command.OBJ_GROUP)
	fileUrl, err := config.GetLocationLocalHost(selectedGroupName + ".json")
	blob, err := common.ReadFile(fileUrl.String())
	//config.GetLocation(config.LID_LOCAL_CONFIG_HOME)
	exportUrl.Path = strings.TrimRight(exportUrl.Path, "/") + "/" + url.PathEscape(selectedGroupName) + ".json"
	if common.ResourceExist(exportUrl) {
		err = common.DeleteResource(exportUrl)
		if err != nil {
			fmt.Println("ERROR:", err)
			os.Exit(1)
		}
	}
	err = common.ExportResource(exportUrl, blob)
	if err != nil {
		fmt.Println("ERROR:", err)
		os.Exit(1)
	}
	command.PrintCommand()
	fmt.Println("Host group", selectedGroupName, "exported successfully.")
	os.Exit(0)
}

func executeImportGroupCommand() {
	common.Application.Stop()
	selectedGroupUrl, err := url.Parse(command.GetValueForCommand(command.OBJ_GROUP))
	if err != nil {
		fmt.Println("ERROR:", err)
		os.Exit(1)
	}
	document, err := common.ImportResource(selectedGroupUrl)
	if err != nil {
		fmt.Println("ERROR:", err)
		os.Exit(1)
	}
	hostGroup := config.AddHostGroupAsBlob(document, selectedGroupUrl.String())
	fmt.Println("Host group", hostGroup.Name, "with", len(hostGroup.Hosts), "hosts imported successfully.")
	command.PrintCommand()
	fmt.Println("Host group", hostGroup.Name, "imported successfully.")
	os.Exit(0)
}

func executeVersionCommand() {
	common.Application.Stop()
	fmt.Println(config.Version)
	os.Exit(0)
}

func executeInstallThisCommand() {
	installDir := command.GetValueForCommand(command.OBJ_THIS)
	src, err := os.Executable()
	if err != nil {
		common.Fail("getting executable path:", err)
	}
	var osCommand = []string{}
	if !common.IsWritable(installDir) && !common.IsWindows() {
		osCommand = append(osCommand, "sudo")
	}
	osCommand = append(osCommand, "cp", src, installDir)
	common.Application.Stop()
	command.PrintCommand()
	binary, lookErr := exec.LookPath(osCommand[0])
	if lookErr != nil {
		common.Fail("Install failed", lookErr)
	}
	command.PrintRawCommand2(osCommand)
	syscall.Exec(binary, osCommand, os.Environ()) // Terminates the current process and forks a new one
	os.Exit(0)
}

func executeEditLocationCommand() {
	value := command.GetValueForCommand(command.CMD_LOCATION)
	values := strings.Split(value, "=")
	if len(values) != 2 {
		common.Fail("Invalid location format. Expected format: <location_key>=<path>", nil)
	}
	if values[0] != config.LID_REMOTE_CONFIG_HOME {
		common.Fail("Invalid location key. Got "+values[0]+" but "+config.LID_REMOTE_CONFIG_HOME+" is only suppored.", nil)
	}
	config.UpdateLocation2(values[0], values[1])
	common.Application.Stop()
	command.PrintCommand()
	fmt.Println("Location updated successfully.")
	os.Exit(0)
}
