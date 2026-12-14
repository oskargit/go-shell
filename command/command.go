package command

import (
	"fmt"
	"gsh/common"
	"gsh/config"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/rivo/tview"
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

type CommandValueType int

const (
	CommandValueNone  CommandValueType = iota // 0
	CommandValueInput                         // 1
	CommandValueMenu                          // 2
)

type CommandInfo struct {
	Command     string
	Value       string
	Host        *config.HostItem
	ValueNeeded CommandValueType
	//	SelectionView   func() DoView
	SelectionView   CommandViewFunc
	SubCommands     []*CommandInfo
	commandExecFunc CommandExecFunc
	User            string
	Password        string
}

// DefaultEngine is the package-level engine used by all global functions.
// It is initialised lazily with the real tview application via InitDefaultEngine.
var DefaultEngine *CommandEngine

// tviewDisplay wraps *tview.Application to satisfy the Display interface.
type tviewDisplay struct{}

func (t tviewDisplay) SetRoot(root tview.Primitive, fullscreen bool) *tview.Application {
	return common.Application.SetRoot(root, fullscreen)
}

func (t tviewDisplay) SetFocus(p tview.Primitive) *tview.Application {
	return common.Application.SetFocus(p)
}

func (t tviewDisplay) Stop() {
	common.Application.Stop()
}

func (t tviewDisplay) Run() error {
	return common.Application.Run()
}

func GetEngine() *CommandEngine {
	if DefaultEngine == nil {
		DefaultEngine = NewEngine(tviewDisplay{})
	}
	return DefaultEngine
}

func CreateCommand(command string, valueNeeded CommandValueType, commandViewFunc CommandViewFunc, commandExecFunc CommandExecFunc, subCommands []*CommandInfo) *CommandInfo {
	commandInfo := CommandInfo{}
	commandInfo.Command = command
	commandInfo.ValueNeeded = valueNeeded
	commandInfo.SelectionView = commandViewFunc
	commandInfo.commandExecFunc = commandExecFunc
	commandInfo.SubCommands = subCommands
	return &commandInfo
}

func TerminateApp() {
	DefaultEngine.display.Stop()
	print("Terminating.\n")
	os.Exit(0)
}

func DisplayFromCommand(commandInfo *CommandInfo, messages ...string) {
	DefaultEngine.DisplayFromCommand(commandInfo, messages...)
}

func DisplayFromDoView(doView *common.DoView) {
	DefaultEngine.DisplayFromDoView(doView)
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
	DefaultEngine.ParseCommands(args)
}

func GetFirstCommand() *CommandInfo {
	return DefaultEngine.GetFirstCommand()
}

func (thisCommandInfo *CommandInfo) GetPreviousCommand() *CommandInfo {
	stack := DefaultEngine.CommandStack
	for idx := range stack {
		commandInfo := stack[idx]
		if strings.HasPrefix(thisCommandInfo.Command, commandInfo.Command) {
			return stack[idx-1]
		}
	}
	return thisCommandInfo
}

func GetLastCommand() *CommandInfo {
	return DefaultEngine.GetLastCommand()
}

func PushCommand(info *CommandInfo) {
	DefaultEngine.PushCommand(info)
}

func PopCommand() *CommandInfo {
	result := DefaultEngine.PopCommand()
	return result
}

func PopCommandAndSetFocusToPreviousCommandView() {
	DefaultEngine.PopCommandAndSetFocusToPreviousCommandView()
}

func SetValueOnLastCommand(value string) {
	DefaultEngine.SetValueOnLastCommand(value)
}

func SetValueAndHostOnLastCommand(value string, host *config.HostItem) {
	DefaultEngine.SetValueAndHostOnLastCommand(value, host)
}

func FindCommandInStack(commandId string) *CommandInfo {
	return DefaultEngine.FindCommandInStack(commandId)
}

func GetValueForCommand(commandId string) string {
	return DefaultEngine.GetValueForCommand(commandId)
}

func GetHostForCommand(commandId string) *config.HostItem {
	return DefaultEngine.GetHostForCommand(commandId)
}

func ExecuteCommand() {
	DefaultEngine.ExecuteCommand()
}

func GetCommandAsString() string {
	return config.ApplicationName + " " + GetCommandPathAsString()
}

func GetCommandPathAsString() string {
	return DefaultEngine.GetCommandPathAsString()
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

func FindCommandInfo(selected string) *CommandInfo {
	return DefaultEngine.FindCommandInfo(selected)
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

func (this *CommandInfo) CloneWithNoSubcommands() *CommandInfo {
	clone := CommandInfo{}
	clone.Command = this.Command
	clone.Value = this.Value
	clone.Host = this.Host
	clone.ValueNeeded = this.ValueNeeded
	clone.SelectionView = this.SelectionView
	clone.SubCommands = []*CommandInfo{}
	clone.commandExecFunc = this.commandExecFunc
	clone.User = this.User
	clone.Password = this.Password
	return &clone
}

func (this *CommandInfo) IsSubCommands() bool {
	return this.SubCommands != nil && len(this.SubCommands) > 0
}

func (this *CommandInfo) IsValueNeeded() bool {
	return this.ValueNeeded == CommandValueInput || this.ValueNeeded == CommandValueMenu
}
