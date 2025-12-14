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

func main() {
	common.InitApplication()
	command.InitTemplate([]*command.CommandInfo{
		command.CreateCommand(command.CMD_MENU, false, views.GetSubMenu, nil, []*command.CommandInfo{
			command.CreateCommand(command.CMD_GOTO, true, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
				command.CreateCommand(command.CMD_EXECUTE, false, nil, executeGoToCommand, nil),
			}),
			command.CreateCommand(command.CMD_EXPORT, false, views.GetSubMenu, nil, []*command.CommandInfo{
				command.CreateCommand(command.CMD_FILE, true, views.GetSelectFilesView, nil, []*command.CommandInfo{
					command.CreateCommand(command.CMD_TO, true, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
						command.CreateCommand(command.CMD_EXECUTE, false, nil, executeCopyToCommand, nil),
					}),
				}),
				command.CreateCommand(command.CMD_SSH_KEY, true, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
					command.CreateCommand(command.CMD_EXECUTE, false, nil, executeSshConfCommand, nil),
				}),
				//command.CreateCommand(command.OBJ_GROUP, true, views.GetSelectHostGroupViewForExport, nil, []*command.CommandInfo{
				//	command.CreateCommand(command.CMD_EXECUTE, false, nil, executeExportGroupCommand, nil),
				//}),
			}),
			//command.CreateCommand(command.CMD_IMPORT, false, views.GetSubMenu, nil, []*command.CommandInfo{
			//	command.CreateCommand(command.CMD_FILE, true, views.GetHostItemViewForImport, nil, []*command.CommandInfo{
			//		command.CreateCommand(command.CMD_HOST, true, views.GetSelectFilesView, nil, []*command.CommandInfo{
			//			command.CreateCommand(command.CMD_EXECUTE, false, nil, executeImportFileCommand, nil),
			//		}),
			//	}),
			//	command.CreateCommand(command.OBJ_GROUP, true, views.GetSelectHostGroupViewForImport, nil, []*command.CommandInfo{
			//		command.CreateCommand(command.CMD_EXECUTE, false, nil, executeImportGroupCommand, nil),
			//	}),
			//}),
			command.CreateCommand(command.CMD_EDIT, false, views.GetSubMenu, nil, []*command.CommandInfo{
				command.CreateCommand(command.OBJ_GROUP, false, views.GetSelectHostGroupViewAndEdit, nil, nil),
				command.CreateCommand(command.CMD_RUNTIME, false, views.GetRuntimeConfigView, nil, nil),
				command.CreateCommand(command.CMD_LOCATION, false, views.GetLocationConfigView, nil, nil),
			}),
			//command.CreateCommand(command.CMD_RUN, false, views.GetSubMenu, nil,
			//	[]*command.CommandInfo{
			//		command.CreateCommand(command.CMD_KIT_INSTALL, true, views.CreateArtifactView, nil, []*command.CommandInfo{
			//			command.CreateCommand(command.CMD_ON, true, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
			//				command.CreateCommand(command.CMD_EXECUTE, false, nil, executeInstallCommand, nil),
			//			}),
			//		}),
			//		command.CreateCommand(command.CMD_KIT_STARTUP, true, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
			//			command.CreateCommand(command.CMD_EXECUTE, false, nil, executeKitStartupCommand, nil),
			//		}),
			//		command.CreateCommand(command.CMD_KIT_SHUTDOWN, true, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
			//			command.CreateCommand(command.CMD_EXECUTE, false, nil, executeKitShutdownCommand, nil),
			//		}),
			//		command.CreateCommand(command.CMD_KIT_RECONFIGURE, true, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
			//			command.CreateCommand(command.CMD_EXECUTE, false, nil, executeKitRefonfigureCommand, nil),
			//		}),
			//	}),
			command.CreateCommand(command.CMD_ABOUT, false, views.GetAbout, nil, nil),
			command.CreateCommand(command.CMD_EXIT, false, nil, command.TerminateApp, nil),
		})})

	config.LoadConfig()
	args := os.Args[1:]
	command.ParseCommands(args)
	if len(command.CommandStack) == 0 {
		command.ClearCommandStack()
		commandInfo := command.FindCommandInfo(command.CMD_MENU)
		command.PushCommand(commandInfo)
		view := commandInfo.SelectionView(commandInfo)
		common.Application.SetRoot(view.View, true).SetFocus(view.Table).Run()
	} else {
		if (command.GetLastCommand().SubCommands == nil || command.GetLastCommand().SubCommands[0].Command == command.CMD_EXECUTE) && command.GetLastCommand().Value != "" {
			command.ExecuteCommand()
		} else {
			command.DisplayFromCommand(command.GetLastCommand())
		}
		return
	}
	fmt.Print("End of main\n")
}

func validateHostAndSelect(hostProvided string) (*config.HostItem, bool) {
	hostsFound := config.FindHostByFilter(hostProvided)
	if len(hostsFound) == 0 {
		println("HostItem not found")
		command.DisplayFromCommand(command.GetLastCommand(), "HostItem "+hostProvided+" not found")
		return nil, true
	} else if len(hostsFound) > 1 {
		println("Multiple hosts found")
		views.SetFilterByHost(hostProvided)
		command.DisplayFromCommand(command.GetLastCommand(), "Multiple hosts found with "+hostProvided+" in its name.")
		return nil, true
	}
	return hostsFound[0], false
}

func executeGoToCommand() {
	command.PrintCommand()
	var osCommand = []string{}
	toCommand := command.FindCommandInStack(command.CMD_GOTO)
	var hostToUse *config.HostItem = nil
	if toCommand.Force {
		hostToUse = toCommand.Host
	} else {
		hostProvided := command.GetValueForCommand(command.CMD_GOTO)
		hostFound, isError := validateHostAndSelect(hostProvided)
		if isError {
			return
		}
		hostToUse = hostFound
	}
	// ssh user@host "echo password | sudo -S -u $USER command"
	host, port := hostToUse.GetHostAndPort()
	if hostToUse.User != "" {
		host = hostToUse.User + "@" + host
	}
	isPreCommandAdded := false
	if hostToUse.PreCommand != "" {
		osCommand = append(osCommand, config.GetRuntimePah(hostToUse.PreCommand))
		isPreCommandAdded = true
	}
	if !isPreCommandAdded && hostToUse.Group.PreCommand != "" {
		osCommand = append(osCommand, config.GetRuntimePah(hostToUse.Group.PreCommand))
		isPreCommandAdded = true
	}
	if isPreCommandAdded {
		osCommand = append(osCommand, "ssh")
	} else {
		osCommand = append(osCommand, config.GetRuntimePah("ssh"))
	}
	if port != "" {
		osCommand = append(osCommand, "-p", port)
	}
	osCommand = append(osCommand, host)
	binary, lookErr := exec.LookPath(osCommand[0])
	if lookErr != nil {
		panic(lookErr)
	}
	common.Application.Stop()
	command.PrintRawCommand2(osCommand)
	syscall.Exec(binary, osCommand, os.Environ()) // Terminates the current process and forks a new one
	os.Exit(0)
}

func executeCopyToCommand() {
	command.PrintCommand()
	pathToFile := command.GetValueForCommand(command.CMD_FILE)
	hostProvided := command.GetValueForCommand(command.CMD_TO)
	hostFound, isError := validateHostAndSelect(hostProvided)
	if isError {
		fmt.Println("Error:", isError)
		return
	}
	var osCommandScp = []string{}
	var osCommandSsh = []string{}
	isPreCommandAdded := false
	if hostFound.PreCommand != "" {
		osCommandScp = append(osCommandScp, config.GetRuntimePah(hostFound.PreCommand))
		osCommandSsh = append(osCommandSsh, config.GetRuntimePah(hostFound.PreCommand))
		isPreCommandAdded = true
	}
	if !isPreCommandAdded && hostFound.Group.PreCommand != "" {
		osCommandScp = append(osCommandScp, config.GetRuntimePah(hostFound.Group.PreCommand))
		osCommandSsh = append(osCommandSsh, config.GetRuntimePah(hostFound.Group.PreCommand))
		isPreCommandAdded = true
	}
	if isPreCommandAdded {
		osCommandScp = append(osCommandScp, "scp")
		osCommandSsh = append(osCommandSsh, "ssh")
	} else {
		osCommandScp = append(osCommandScp, config.GetRuntimePah("scp"))
		osCommandSsh = append(osCommandSsh, config.GetRuntimePah("ssh"))
	}
	host, port := hostFound.GetHostAndPort()
	if hostFound.User != "" {
		host = hostFound.User + "@" + host
	}
	if port != "" {
		osCommandScp = append(osCommandScp, "-P", port)
		osCommandSsh = append(osCommandSsh, "-p", port)
	}
	osCommandScp = append(osCommandScp, pathToFile, host+":/tmp/")
	osCommandSsh = append(osCommandSsh, host, "chmod", "666", "/tmp/"+filepath.Base(pathToFile))
	common.Application.Stop()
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
	fmt.Println("Command finished successfully")
	os.Exit(0)
}

func executeSshConfCommand() {
	command.PrintCommand()
	hostProvided := command.GetValueForCommand(command.CMD_SSH_KEY)
	hostFound, isError := validateHostAndSelect(hostProvided)
	if isError {
		return
	}
	host, port := hostFound.GetHostAndPort()
	if hostFound.User != "" {
		host = hostFound.User + "@" + host
	}
	var osCommand = []string{}
	if hostFound.PreCommand != "" {
		osCommand = append(osCommand, config.GetRuntimePah(hostFound.PreCommand))
	}
	osCommand = append(osCommand, config.GetRuntimePah("ssh-copy-id"))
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
	fmt.Println("Command finished successfully")
	os.Exit(0)
}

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
		osCommand = append(osCommand, config.GetRuntimePah(hostInfo.PreCommand))
	}
	if hostInfo.Command != "" {
		osCommand = append(osCommand, config.GetRuntimePah(hostInfo.Command))
	} else {
		osCommand = append(osCommand, config.GetRuntimePah("ssh"))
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
		fmt.Println("ERROR:", err)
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
	os.Exit(0)
}

func executeImportFileCommand() {

}
