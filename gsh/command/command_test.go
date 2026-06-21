package command

import (
	"gsh/common"
	"runtime/debug"
	"testing"
)

type TestCallback func(execCalled bool)

var engine *CommandEngine
var defaultDoView *common.DoView

func initTest(viewFunc CommandViewFunc, execFunc CommandExecFunc) {
	mock := &MockDisplay{}
	engine = NewEngine(mock)
	engine.SetRoot(CreateCommand(CMD_MENU, CommandValueMenu, viewFunc, nil, []*CommandInfo{})).
		Add(CreateCommand(CMD_GOTO, CommandValueInput, viewFunc, nil, []*CommandInfo{
			CreateCommand(CMD_EXECUTE, CommandValueNone, nil, execFunc, nil),
		})).
		Add(CreateCommand(CMD_EXPORT, CommandValueMenu, viewFunc, nil, []*CommandInfo{
			CreateCommand(CMD_FILE, CommandValueInput, viewFunc, nil, []*CommandInfo{
				CreateCommand(CMD_TO, CommandValueInput, viewFunc, nil, []*CommandInfo{
					CreateCommand(CMD_EXECUTE, CommandValueNone, nil, execFunc, nil),
				}),
			}),
			CreateCommand(CMD_SSH_KEY, CommandValueMenu, viewFunc, nil, []*CommandInfo{
				CreateCommand(CMD_HOST, CommandValueInput, viewFunc, nil, []*CommandInfo{
					CreateCommand(CMD_EXECUTE, CommandValueNone, nil, execFunc, nil),
				}),
				CreateCommand(OBJ_GROUP, CommandValueInput, viewFunc, nil, []*CommandInfo{
					CreateCommand(OBJ_CREDENTIALS, CommandValueInput, viewFunc, nil, []*CommandInfo{
						CreateCommand(CMD_EXECUTE, CommandValueNone, nil, execFunc, nil),
					}),
				}),
			}),
			CreateCommand(OBJ_GROUP, CommandValueInput, viewFunc, nil, []*CommandInfo{
				CreateCommand(CMD_EXECUTE, CommandValueNone, nil, execFunc, nil),
			}),
		}),
		).
		Add(CreateCommand(CMD_SHOW, CommandValueMenu, viewFunc, nil, []*CommandInfo{
			CreateCommand(CMD_VERSION, CommandValueNone, nil, execFunc, []*CommandInfo{
				//CreateCommand(CMD_EXECUTE, CommandValueNone, nil, execFunc, nil),
			}),
			CreateCommand(CMD_ABOUT, CommandValueInput, viewFunc, nil, nil),
		})).
		Add(CreateCommand(CMD_EXIT, CommandValueNone, nil, execFunc, nil))

	defaultDoView = common.CreateTestView()
}

/*
From command line:

	(no arguments) -> value missing, display menu
	export -> value missing, display menu
	export sshkey group -> value missing, display form
	export sshkey group test_environment_basic -> exec next command
	export sshkey group test_environment_basic credential -> value missing, display form
	export sshkey group test_environment_basic credential supersecret -> value provided, exet next command
*/
func TestExecuteCommand(t *testing.T) {
	var actCommandInfo *CommandInfo = nil
	initTest(
		func(commandInfo *CommandInfo) *common.DoView {
			actCommandInfo = commandInfo
			return defaultDoView
		},
		func() {
			actCommandInfo = engine.GetLastCommand()
		})

	engine.ParseCommands([]string{}).ExecuteCommand()
	verify(actCommandInfo, CMD_MENU, t)

	engine.ParseCommands([]string{CMD_EXPORT}).ExecuteCommand()
	verify(actCommandInfo, CMD_EXPORT, t)

	engine.ParseCommands([]string{CMD_EXPORT, CMD_SSH_KEY, OBJ_GROUP}).ExecuteCommand()
	verify(actCommandInfo, OBJ_GROUP, t)

	engine.ParseCommands([]string{CMD_EXPORT, CMD_SSH_KEY, OBJ_GROUP, "some_group"}).ExecuteCommand()
	verify(actCommandInfo, OBJ_CREDENTIALS, t)

	engine.ParseCommands([]string{CMD_EXPORT, CMD_SSH_KEY, OBJ_GROUP, "some_group", OBJ_CREDENTIALS}).ExecuteCommand()
	verify(actCommandInfo, OBJ_CREDENTIALS, t)

	engine.ParseCommands([]string{CMD_EXPORT, CMD_SSH_KEY, OBJ_GROUP, "some_group", OBJ_CREDENTIALS, "swordfish"}).ExecuteCommand()
	verify(actCommandInfo, CMD_EXECUTE, t)

	//
	engine.ParseCommands([]string{CMD_SHOW, CMD_VERSION}).ExecuteCommand()
	verify(actCommandInfo, CMD_VERSION, t)

	engine.ParseCommands([]string{CMD_SHOW, CMD_ABOUT}).ExecuteCommand()
	verify(actCommandInfo, CMD_ABOUT, t)

	engine.ParseCommands([]string{CMD_EXIT}).ExecuteCommand()
	verify(actCommandInfo, CMD_EXIT, t)
}

func verify(actCommandInfo *CommandInfo, expCommandId string, t *testing.T) {
	if !(actCommandInfo != nil && actCommandInfo.Command == expCommandId) {
		t.Error("Expected commandID '" + expCommandId + "' but got '" + actCommandInfo.Command + "' for command '" + engine.GetCommandPathAsString() + "'")
		debug.PrintStack()
	}
}
