package command

import "testing"

/*
From command line:

	(no arguments) -> value missing, display menu
	export -> value missing, display menu
	export sshkey group -> value missing, display form
	export sshkey group test_environment_basic -> exec next command
	export sshkey group test_environment_basic credential -> value missing, display form
	export sshkey group test_environment_basic credential supersecret -> value provided, exec next command
*/
func TestExecuteCommand(t *testing.T) {
	//tests := []struct {
	//	testId string
	//	names  []string
	//	name   string
	//	suffix string
	//}

	ParseCommands([]string{"export"})

	ExecuteCommand()
}
