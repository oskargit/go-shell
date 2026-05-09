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
	//	var commandInfoMap []*command.CommandInfo

	command.CommandInfoMap = append(command.CommandInfoMap, command.CreateCommand(command.CMD_GOTO, true, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
		command.CreateCommand(command.CMD_EXECUTE, false, nil, executeGoToCommand, nil),
	}),
	)

	command.CommandInfoMap = append(command.CommandInfoMap, command.CreateCommand(command.CMD_EXPORT, false, views.GetSubMenu, nil, []*command.CommandInfo{
		command.CreateCommand(command.CMD_FILE, true, views.GetSelectFilesView, nil, []*command.CommandInfo{
			command.CreateCommand(command.CMD_TO, true, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
				command.CreateCommand(command.CMD_EXECUTE, false, nil, executeExportFileCommand, nil),
			}),
		}),
		command.CreateCommand(command.CMD_SSH_KEY, false, views.GetSubMenu, nil, []*command.CommandInfo{
			command.CreateCommand(command.CMD_HOST, true, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
				command.CreateCommand(command.CMD_EXECUTE, false, nil, executeExportSshToHostItemCommand, nil),
			}),
			command.CreateCommand(command.OBJ_GROUP, true, views.GetSelectHostGroupViewForExport, nil, []*command.CommandInfo{
				command.CreateCommand(command.CMD_EXECUTE, false, nil, executeExportSshToHostGroupCommand, nil),
			}),
		}),
		//command.CreateCommand(command.CMD_SSH_KEY, true, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
		//	command.CreateCommand(command.CMD_EXECUTE, false, nil, executeSshConfCommand, nil),
		//}),
		command.CreateCommand(command.OBJ_GROUP, true, views.GetSelectHostGroupViewForExport, nil, []*command.CommandInfo{
			command.CreateCommand(command.CMD_EXECUTE, false, nil, executeExportGroupCommand, nil),
		}),
	}),
	)

	command.CommandInfoMap = append(command.CommandInfoMap, command.CreateCommand(command.CMD_IMPORT, false, views.GetSubMenu, nil, []*command.CommandInfo{
		command.CreateCommand(command.CMD_FROM, true, views.GetHostItemViewForImport, nil, []*command.CommandInfo{
			command.CreateCommand(command.CMD_FILE, true, views.GetSelectFilesView, nil, []*command.CommandInfo{
				command.CreateCommand(command.CMD_EXECUTE, false, nil, executeImportFileCommand, nil),
			}),
		}),
		command.CreateCommand(command.OBJ_GROUP, true, views.GetSelectHostGroupViewForImport, nil, []*command.CommandInfo{
			command.CreateCommand(command.CMD_EXECUTE, false, nil, executeImportGroupCommand, nil),
		}),
	}),
	)

	command.CommandInfoMap = append(command.CommandInfoMap, command.CreateCommand(command.CMD_EDIT, false, views.GetSubMenu, nil, []*command.CommandInfo{
		command.CreateCommand(command.OBJ_GROUP, true, views.GetSelectHostGroupViewAndEdit, nil, nil),
		command.CreateCommand(command.CMD_RUNTIME, false, views.GetRuntimeConfigView, nil, nil),
		command.CreateCommand(command.CMD_LOCATION, true, views.GetLocationConfigView, nil, []*command.CommandInfo{
			command.CreateCommand(command.CMD_EXECUTE, false, nil, executeEditLocationCommand, nil),
		}),
		command.CreateCommand(command.OBJ_SSHPASS, false, views.GetSubMenu, nil, []*command.CommandInfo{
			command.CreateCommand(command.CMD_CREATE, true, views.EditSshPassConfigView, nil, nil),
			command.CreateCommand(command.CMD_EDIT, true, views.EditSshPassConfigView, nil, nil),
			command.CreateCommand(command.CMD_DELETE, true, views.EditSshPassConfigView, nil, nil),
		}),
	}),
	)

	if addRun {
		command.CommandInfoMap = append(command.CommandInfoMap, command.CreateCommand(command.CMD_RUN, false, views.GetSubMenu, nil,
			[]*command.CommandInfo{
				command.CreateCommand(command.CMD_KIT_INSTALL, true, views.CreateArtifactView, nil, []*command.CommandInfo{
					command.CreateCommand(command.CMD_ON, true, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
						command.CreateCommand(command.CMD_EXECUTE, false, nil, executeInstallCommand, nil),
					}),
				}),
				command.CreateCommand(command.CMD_KIT_STARTUP, true, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
					command.CreateCommand(command.CMD_EXECUTE, false, nil, executeKitStartupCommand, nil),
				}),
				command.CreateCommand(command.CMD_KIT_SHUTDOWN, true, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
					command.CreateCommand(command.CMD_EXECUTE, false, nil, executeKitShutdownCommand, nil),
				}),
				command.CreateCommand(command.CMD_KIT_RECONFIGURE, true, views.GetHostItemViewForGoto, nil, []*command.CommandInfo{
					command.CreateCommand(command.CMD_EXECUTE, false, nil, executeKitRefonfigureCommand, nil),
				}),
			}),
		)
	}
	if addBrowse {
		command.CommandInfoMap = append(command.CommandInfoMap,
			command.CreateCommand(command.CMD_BROWSE, false, nil, nil, []*command.CommandInfo{
				command.CreateCommand(command.OBJ_ARTIFACT, false, views.GetBrowseArtifactView, nil, nil),
			}),
		)
	}
	command.CommandInfoMap = append(command.CommandInfoMap,
		command.CreateCommand(command.CMD_INSTALL, false, views.GetSubMenu, nil, []*command.CommandInfo{
			command.CreateCommand(command.OBJ_THIS, true, views.GetInstallView, nil, []*command.CommandInfo{
				command.CreateCommand(command.CMD_EXECUTE, false, nil, executeInstallThisCommand, nil),
			}),
		}),
		command.CreateCommand(command.CMD_SHOW, false, views.GetSubMenu, nil, []*command.CommandInfo{
			command.CreateCommand(command.CMD_VERSION, false, nil, nil, []*command.CommandInfo{
				command.CreateCommand(command.CMD_EXECUTE, false, nil, executeVersionCommand, nil),
			}),
			command.CreateCommand(command.CMD_ABOUT, false, views.GetAbout, nil, nil),
		}),
		command.CreateCommand(command.CMD_EXIT, false, nil, command.TerminateApp, nil),
	)
	command.InitTemplate([]*command.CommandInfo{
		command.CreateCommand(command.CMD_MENU, false, views.GetSubMenu, nil, command.CommandInfoMap), //[]*command.CommandInfo{
	})

	config.LoadConfig()
	args := os.Args[1:]
	command.ParseCommands(args)
	if (command.GetLastCommand().SubCommands == nil || command.GetLastCommand().SubCommands[0].Command == command.CMD_EXECUTE) &&
		(!command.GetLastCommand().ValueNeeded || command.GetLastCommand().ValueNeeded && command.GetLastCommand().Value != "") {
		command.ExecuteCommand()
	} else {
		command.DisplayFromCommand(command.GetLastCommand())
	}
	return
}

func validateHostAndSelect(hostItemProvided string) (*config.HostItem, bool) {
	hostsFound := config.FindHostByFilter(hostItemProvided)
	if len(hostsFound) == 0 {
		println("HostItem not found")
		command.DisplayFromCommand(command.GetLastCommand(), "HostItem "+hostItemProvided+" not found")
		return nil, true
	} else if len(hostsFound) > 1 {
		println("Multiple hosts found")
		views.SetFilterByHost(hostItemProvided)
		command.DisplayFromCommand(command.GetLastCommand(), "Multiple hosts found with "+hostItemProvided+" in its name.")
		return nil, true
	}
	return hostsFound[0], false
}

func validateHostGroupAndSelect(hostGroupProvided string) (*config.HostGroup, bool) {
	hostGroupFound := config.FindHostGroupByName(hostGroupProvided)
	if len(hostGroupFound) == 0 {
		println("Group not found")
		command.DisplayFromCommand(command.GetLastCommand(), "HostItem "+hostGroupProvided+" not found")
		return nil, true
	} else if len(hostGroupFound) > 1 {
		println("Multiple groups found")
		//views.SetFilterByHost(hostGroupProvided)
		command.DisplayFromCommand(command.GetLastCommand(), "Multiple hosts found with "+hostGroupProvided+" in its name.")
		return nil, true
	}
	return hostGroupFound[0], false
}

func executeGoToCommand() {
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
	hostProvided := command.GetValueForCommand(command.CMD_TO)
	hostFound, isError := validateHostAndSelect(hostProvided)
	if isError {
		fmt.Println("Error:", isError)
		return
	}
	destination := hostFound.GetHostNameWithUser() + ":/tmp/"
	osCommandScp := append(hostFound.GetScpCommand(), pathToFile, destination)
	osCommandSsh := append(hostFound.GetSshCommand(), "chmod", "666", "/tmp/"+filepath.Base(pathToFile))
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

func executeExportSshToHostGroupCommand() {
	command.PrintCommand()
	hostGroupProvided := command.GetValueForCommand(command.OBJ_GROUP)
	hostGroupFound, isError := validateHostGroupAndSelect(hostGroupProvided)
	if isError {
		return
	}
	executeSshExport(hostGroupFound.Hosts)
}

func executeSshExport(hostItems []*config.HostItem) {
	for _, hostFound := range hostItems {
		host, port := hostFound.GetHostAndPort()
		if hostFound.User != "" {
			host = hostFound.User + "@" + host
		}
		var osCommand = []string{}
		if hostFound.PreCommand != "" {
			osCommand = append(osCommand, config.GetRuntimePath(hostFound.PreCommand))
		}

		//osCommandExport := []string{"export SSHPASS=dummy"}
		//cmd := exec.Command(osCommandExport[0])
		//_, err := cmd.Output()
		//if err != nil {
		//
		//}

		//		if hostFound.Group.UseSshPass {
		//			osCommand = append(osCommand, config.GetRuntimePath("sshpass"), "-p", hostFound.Password)
		//		}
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

func executeExportSshToHostItemCommand() {
	command.PrintCommand()
	hostNodeProvided := command.GetValueForCommand(command.CMD_HOST)
	hostFound, isError := validateHostAndSelect(hostNodeProvided)
	if isError {
		return
	}
	executeSshExport([]*config.HostItem{hostFound})
	//host, port := hostFound.GetHostAndPort()
	//if hostFound.User != "" {
	//	host = hostFound.User + "@" + host
	//}
	//var osCommand = []string{}
	//if hostFound.PreCommand != "" {
	//	osCommand = append(osCommand, config.GetRuntimePath(hostFound.PreCommand))
	//}
	//osCommand = append(osCommand, config.GetRuntimePath("ssh-copy-id"))
	//if port != "" {
	//	osCommand = append(osCommand, "-p", port)
	//}
	//osCommand = append(osCommand, host)
	//common.Application.Stop()
	//cmd := exec.Command(osCommand[0], osCommand[1:]...)
	//command.PrintRawCommand(cmd)
	//output, err := cmd.CombinedOutput()
	//if err != nil {
	//	fmt.Println("Error:", err, "-", string(output))
	//	os.Exit(cmd.ProcessState.ExitCode())
	//}
	//fmt.Println("Command finished successfully")
	//os.Exit(0)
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
