package command

import (
	"fmt"
	"gsh/common"
	"gsh/config"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

const CMD_EXECUTE = "execute"
const CMD_MENU = "menu"
const CMD_EXPORT = "export"
const CMD_GOTO = "goto"
const CMD_FROM = "from"
const CMD_TO = "to"
const CMD_ON = "on"
const CMD_HOST = "host"
const CMD_FILE = "file"
const CMD_EXIT = "exit"
const CMD_EDIT = "edit"
const CMD_RUNTIME = "runtime"
const CMD_LOCATION = "location"
const CMD_IMPORT = "import"
const CMD_SHOW = "show"

const OBJ_HOSTS = "hosts"
const OBJ_GROUP = "group"

const CMD_SSH_KEY = "sshkey"
const CMD_RUN = "run"
const CMD_KIT_INSTALL = "install"
const CMD_KIT_RECONFIGURE = "reconfigure"
const CMD_KIT_STARTUP = "startup"
const CMD_KIT_SHUTDOWN = "shutdown"
const CMD_ABOUT = "about"
const CMD_VERSION = "version"
const CMD_INSTALL = "install"
const OBJ_THIS = "this"
const CMD_BROWSE = "browse"
const OBJ_ARTIFACT = "artifact"
const OBJ_SSHPASS = "sshpass"
const CMD_CREATE = "create"
const CMD_DELETE = "delete"
const OBJ_CREDENTIALS = "credentials"

type CommandViewFunc func(commandInfo *CommandInfo) *common.DoView
type CommandExecFunc func()

type CommandInfo struct {
	Command     string
	Value       string
	Host        *config.HostItem
	ValueNeeded bool
	//	SelectionView   func() DoView
	SelectionView   CommandViewFunc
	SubCommands     []*CommandInfo
	commandExecFunc CommandExecFunc
	User            string
	Password        string
}

// var App *tview.Application
var CommandStack []*CommandInfo
var commandTemplate []*CommandInfo
var CommandInfoMap []*CommandInfo

func CreateCommand(command string, valueNeeded bool, view CommandViewFunc, commandExecFunc CommandExecFunc, subCommands []*CommandInfo) *CommandInfo {
	commandInfo := CommandInfo{}
	commandInfo.Command = command
	commandInfo.ValueNeeded = valueNeeded
	commandInfo.SelectionView = view
	commandInfo.commandExecFunc = commandExecFunc
	commandInfo.SubCommands = subCommands
	return &commandInfo
}

//func (commandInfo *CommandInfo) GetSelectionView() CommandViewFunc {
//	return commandInfo.SelectionView
//}

func TerminateApp() {
	common.Application.Stop()
	print("Terminating.\n")
	os.Exit(0)
}

func DisplayFromCommand(commandInfo *CommandInfo, messages ...string) {
	if commandInfo.SelectionView == nil {
		commandInfo = PopCommand()
		if commandInfo.SelectionView == nil {
			fmt.Println("No view found for command " + commandInfo.Command)
			TerminateApp()
			return
		}
	}

	view := commandInfo.SelectionView(commandInfo)
	if len(messages) > 0 {
		view.SetMessage(messages[0])
	}
	DisplayFromDoView(view)
}

var isApplicationRunDone = false

func DisplayFromDoView(doView *common.DoView) {
	common.Application.SetRoot(*doView.GetMainView(), true).SetFocus(doView.GetFocusView())
	//if doView.Table != nil {
	//	common.Application.SetRoot(doView.View, true).SetFocus(doView.Table) //.Run()
	//} else if doView.TreeView != nil {
	//	common.Application.SetRoot(doView.View, true).SetFocus(doView.TreeView) //.Run()
	//} else if doView.Form != nil {
	//	common.Application.SetRoot(doView.View, true).SetFocus(doView.Form) //.Run()
	//}
	if !isApplicationRunDone {
		isApplicationRunDone = true
		common.Application.Run()
	}
}

func FindCommandInfo(selected string) *CommandInfo {
	mainMenuCommand := FindCommandInfoInList(CMD_MENU, commandTemplate)
	if selected == CMD_MENU { // TODO Need a better solution to this
		return mainMenuCommand
	}
	return FindCommandInfoInList(selected, mainMenuCommand.SubCommands)
}

func FindCommandInfoInList(selected string, commandInfoList []*CommandInfo) *CommandInfo {
	for idx := range commandInfoList {
		commandInfo := commandInfoList[idx]
		if strings.HasPrefix(selected, commandInfo.Command) {
			return commandInfo
		}
	}
	return &CommandInfo{}
}

func GetSubCommands(commandId string) []*CommandInfo {
	commandInfo := FindCommandInfo(commandId)
	if commandInfo.SubCommands == nil {
		return []*CommandInfo{}
	}
	return commandInfo.SubCommands
}

func ParseCommands(args []string) {
	parsedCommands := []*CommandInfo{commandTemplate[0]}
	CommandStack = parseCommandsInt(args, 0, parsedCommands, commandTemplate[0].SubCommands)
}

func parseCommandsInt(args []string, argPos int, parsedCommands []*CommandInfo, templateCommands []*CommandInfo) []*CommandInfo {
	if len(args) > argPos {
		argument := args[argPos]
		//println("Processing argument " + argument)
		for idx := range templateCommands {
			commandInfo := templateCommands[idx]
			//println("Processing command " + commandInfo.Command)
			if strings.HasPrefix(commandInfo.Command, argument) || strings.Contains(commandInfo.Command, argument) {
				//println("Found command " + commandInfo.Command)
				if commandInfo.ValueNeeded && len(args) > argPos+1 {
					argPos++
					commandInfo.ParseValue(args[argPos])
				}
				parsedCommands = append(parsedCommands, commandInfo)
				if commandInfo.SubCommands != nil {
					parsedCommands = parseCommandsInt(args, argPos+1, parsedCommands, commandInfo.SubCommands)
				}
				break
			} else {
				//println("No command found")
			}
		}
	}
	return parsedCommands
}

func GetFirstCommand() *CommandInfo {
	return CommandStack[0]
}

func (thisCommandInfo *CommandInfo) GetPreviousCommand() *CommandInfo {
	for idx := range CommandStack {
		commandInfo := CommandStack[idx]
		if strings.HasPrefix(thisCommandInfo.Command, commandInfo.Command) {
			return CommandStack[idx-1]
		}
	}

	return thisCommandInfo
}

func GetLastCommand() *CommandInfo {
	return CommandStack[len(CommandStack)-1]
}

func ClearCommandStack() {
	CommandStack = []*CommandInfo{}
}

func PushCommand(info *CommandInfo) {
	CommandStack = append(CommandStack, info)
}

func PopCommand() *CommandInfo {
	if len(CommandStack) > 0 {
		CommandStack = CommandStack[:len(CommandStack)-1]
	}
	if len(CommandStack) <= 0 {
		return FindCommandInfo(CMD_MENU)
	}
	return CommandStack[len(CommandStack)-1]
}

func PopCommandAndSetFocusToPreviousCommandView() {
	commandInfo := PopCommand()
	parentDoView := commandInfo.SelectionView(commandInfo)
	common.Application.SetRoot(*parentDoView.GetMainView(), true).SetFocus(parentDoView.GetFocusView())
}

func SetValueOnLastCommand(value string) {
	CommandStack[len(CommandStack)-1].Value = value
}

func SetValueAndHostOnLastCommand(value string, host *config.HostItem) {
	idx := len(CommandStack) - 1
	CommandStack[idx].Value = value
	CommandStack[idx].Host = host
}

func FindCommandInStack(commandId string) *CommandInfo {
	for idx := range CommandStack {
		commandInfo := CommandStack[idx]
		if strings.HasPrefix(commandId, commandInfo.Command) {
			return commandInfo
		}
	}
	return &CommandInfo{}
}

func GetValueForCommand(commandId string) string {
	commandInfo := FindCommandInStack(commandId)
	return commandInfo.Value
}

func GetHostForCommand(commandId string) *config.HostItem {
	commandInfo := FindCommandInStack(commandId)
	return commandInfo.Host
}

func ExecuteCommand() {
	commandInfo := GetLastCommand()
	if commandInfo.ValueNeeded && !commandInfo.IsValue() && commandInfo.SelectionView != nil {
		DisplayFromCommand(commandInfo)
	} else if commandInfo.SubCommands != nil && len(commandInfo.SubCommands) > 0 /*&& commandInfo.SubCommands[0].Command != CMD_EXECUTE*/ {
		PushCommand(commandInfo.SubCommands[0]) //Need a better solution for this
		ExecuteCommand()
	} else if commandInfo.commandExecFunc != nil {
		commandInfo.commandExecFunc()
	} else {
		DisplayFromCommand(commandInfo)
		//panic("No commandExecFunc found for command " + commandInfo.Command)
	}
}
func GetCommandAsString() string {
	return config.ApplicationName + " " + GetCommandPathAsString()
}

func GetCommandPathAsString() string {
	commandString := ""
	for i := 1; i < len(CommandStack); i++ {
		if CommandStack[i].Command == CMD_EXECUTE {
			break
		}
		value := strings.TrimSpace(CommandStack[i].Value)
		if value == "" && strings.TrimSpace(CommandStack[i].Password) != "" {
			value = strings.TrimSpace(CommandStack[i].Password) //"***"
		}

		if value == "" {
			commandString += strings.TrimSpace(CommandStack[i].Command) + " "
		} else {
			commandString += strings.TrimSpace(CommandStack[i].Command) + " " + value + " "
		}
	}
	return commandString
}

func PrintCommand() {
	fmt.Println("Executing " + config.ApplicationName + " command: " + GetCommandAsString())
}

var sshpassRe = regexp.MustCompile(`(sshpass\s+-p\s+)\S+`)

func maskSshpassPassword(s string) string {
	return sshpassRe.ReplaceAllString(s, "${1}***")
}

func PrintRawCommand(cmd *exec.Cmd) {
	fmt.Println("        -> os command: " + maskSshpassPassword(cmd.String()))
}

func PrintRawCommand2(commands []string) {
	fmt.Println("        -> os command: " + maskSshpassPassword(strings.Join(commands, " ")))
}

func InitTemplate(commandTemplateArg []*CommandInfo) {
	commandTemplate = commandTemplateArg
}
func GetRootCommands() []*CommandInfo {
	commandInfo := []*CommandInfo{}
	for i := 0; i < len(commandTemplate); i++ {
		commandInfo = append(commandInfo, commandTemplate[i])
	}

	return commandInfo
}

func (thisCommandInfo *CommandInfo) IsValue() bool {
	if strings.TrimSpace(thisCommandInfo.Value) != "" ||
		strings.TrimSpace(thisCommandInfo.User) != "" ||
		strings.TrimSpace(thisCommandInfo.Password) != "" {
		return true
	}
	return false
}

func (thisCommandInfo *CommandInfo) ParseValue(value string) {
	if thisCommandInfo.Command == OBJ_CREDENTIALS {
		thisCommandInfo.Password = strings.TrimSpace(value)
	} else {
		thisCommandInfo.Value = strings.TrimSpace(value)
	}
}
