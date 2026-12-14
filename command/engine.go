package command

import (
	"fmt"
	"gsh/common"
	"gsh/config"
	"strings"

	"github.com/rivo/tview"
)

// Display abstracts tview.Application so tests can inject a mock instead of a real TUI.
type Display interface {
	SetRoot(root tview.Primitive, fullscreen bool) *tview.Application
	SetFocus(p tview.Primitive) *tview.Application
	Stop()
	Run() error
}

// CommandEngine holds all mutable command state.
// Use NewEngine for tests;
// the package-level functions use DefaultEngine which wraps common.Application.
type CommandEngine struct {
	CommandStack    []*CommandInfo
	rootCommandInfo *CommandInfo
	//CommandInfoMap  []*CommandInfo
	display    Display
	appRunDone bool
}

// NewEngine creates a CommandEngine with the given Display implementation.
func NewEngine(d Display) *CommandEngine {
	return &CommandEngine{display: d}
}

func (e *CommandEngine) ParseCommands(args []string) *CommandEngine {
	e.CommandStack = []*CommandInfo{e.rootCommandInfo}
	if len(args) != 0 {
		parsedCommands := e.parseCommandsInt(args, 0, []*CommandInfo{}, e.rootCommandInfo.SubCommands)
		e.CommandStack = append(e.CommandStack, parsedCommands...)
	}
	return e
}

func (e *CommandEngine) parseCommandsInt(args []string, argPos int, parsedCommands []*CommandInfo, templateCommands []*CommandInfo) []*CommandInfo {
	if len(args) > argPos {
		argument := args[argPos]
		for idx := range templateCommands {
			commandInfoFound := templateCommands[idx]
			if strings.HasPrefix(commandInfoFound.Command, argument) || strings.Contains(commandInfoFound.Command, argument) {
				if commandInfoFound.ValueNeeded == CommandValueInput && len(args) > argPos+1 {
					argPos++
					commandInfoFound.ParseValue(args[argPos])
				}
				commandInfoToUse := commandInfoFound //.CloneWithNoSubcommands()
				parsedCommands = append(parsedCommands, commandInfoToUse)
				if commandInfoFound.SubCommands != nil {
					parsedCommands = e.parseCommandsInt(args, argPos+1, parsedCommands, commandInfoFound.SubCommands)
				}
				break
			}
		}
	}
	return parsedCommands
}

func (e *CommandEngine) GetFirstCommand() *CommandInfo {
	return e.CommandStack[0]
}

func (e *CommandEngine) GetLastCommand() *CommandInfo {
	return e.CommandStack[len(e.CommandStack)-1]
}

func (e *CommandEngine) ClearCommandStack() {
	e.CommandStack = []*CommandInfo{}
}

func (e *CommandEngine) PushCommand(info *CommandInfo) {
	e.CommandStack = append(e.CommandStack, info)
}

func (e *CommandEngine) PopCommand() *CommandInfo {
	if len(e.CommandStack) > 0 {
		e.CommandStack = e.CommandStack[:len(e.CommandStack)-1]
	}
	if len(e.CommandStack) <= 0 {
		return e.FindCommandInfo(CMD_MENU)
	}
	return e.CommandStack[len(e.CommandStack)-1]
}

func (e *CommandEngine) PopCommandAndSetFocusToPreviousCommandView() {
	commandInfo := e.PopCommand()
	parentDoView := commandInfo.SelectionView(commandInfo)
	e.display.SetRoot(*parentDoView.GetMainView(), true).SetFocus(parentDoView.GetFocusView())
}

func (e *CommandEngine) SetValueOnLastCommand(value string) {
	e.CommandStack[len(e.CommandStack)-1].Value = value
}

func (e *CommandEngine) SetValueAndHostOnLastCommand(value string, host *config.HostItem) {
	idx := len(e.CommandStack) - 1
	e.CommandStack[idx].Value = value
	e.CommandStack[idx].Host = host
}

func (e *CommandEngine) FindCommandInStack(commandId string) *CommandInfo {
	for idx := range e.CommandStack {
		commandInfo := e.CommandStack[idx]
		if strings.HasPrefix(commandId, commandInfo.Command) {
			return commandInfo
		}
	}
	return &CommandInfo{}
}

func (e *CommandEngine) GetValueForCommand(commandId string) string {
	return e.FindCommandInStack(commandId).Value
}

func (e *CommandEngine) GetHostForCommand(commandId string) *config.HostItem {
	return e.FindCommandInStack(commandId).Host
}

func (e *CommandEngine) FindCommandInfo(selected string) *CommandInfo {
	//mainMenuCommand := FindCommandInfoInList(CMD_MENU, e.commandTemplate)
	if selected == CMD_MENU {
		return e.rootCommandInfo
	}
	return FindCommandInfoInList(selected, e.rootCommandInfo.SubCommands)
}

func (e *CommandEngine) DisplayFromCommand(commandInfo *CommandInfo, messages ...string) {
	if commandInfo.SelectionView == nil {
		commandInfo = e.PopCommand()
		if commandInfo.SelectionView == nil {
			fmt.Println("No view found for command " + commandInfo.Command)
			e.display.Stop()
			return
		}
	}
	view := commandInfo.SelectionView(commandInfo)
	if len(messages) > 0 {
		view.SetMessage(messages[0])
	}
	e.DisplayFromDoView(view)
}

func (e *CommandEngine) DisplayFromDoView(doView *common.DoView) {
	mainView := doView.GetMainView()
	focusView := doView.GetFocusView()
	//	e.display.SetRoot(*doView.GetMainView(), true).SetFocus(doView.GetFocusView())
	e.display.SetRoot(*mainView, true).SetFocus(focusView)
	if !e.appRunDone {
		e.appRunDone = true
		e.display.Run()
	}
}

func (e *CommandEngine) ExecuteCommand() {
	commandInfo := e.GetLastCommand()
	if commandInfo.IsValueNeeded() {
		if (commandInfo.IsValue()) && commandInfo.IsSubCommands() {
			e.PushCommand(commandInfo.SubCommands[0])
			e.ExecuteCommand()
		} else {
			e.DisplayFromCommand(commandInfo)
		}
	} else {
		commandInfo.commandExecFunc()
	}

}

func (engine *CommandEngine) SetRoot(rootCommandInfo *CommandInfo) *CommandEngine {
	engine.rootCommandInfo = rootCommandInfo
	return engine
}

func (engine *CommandEngine) Add(commandInfo *CommandInfo) *CommandEngine {
	engine.rootCommandInfo.SubCommands = append(engine.rootCommandInfo.SubCommands, commandInfo)
	return engine
}

func (e *CommandEngine) GetCommandPathAsString() string {
	//stack := DefaultEngine.CommandStack
	commandString := ""
	for i := 1; i < len(e.CommandStack); i++ {
		if e.CommandStack[i].Command == CMD_EXECUTE {
			break
		}
		value := strings.TrimSpace(e.CommandStack[i].Value)
		if value == "" && strings.TrimSpace(e.CommandStack[i].Password) != "" {
			value = strings.TrimSpace(e.CommandStack[i].Password)
		}
		if value == "" {
			commandString += strings.TrimSpace(e.CommandStack[i].Command) + " "
		} else {
			commandString += strings.TrimSpace(e.CommandStack[i].Command) + " " + value + " "
		}
	}
	return commandString
}
