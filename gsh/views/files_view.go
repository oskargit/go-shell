package views

import (
	"fmt"
	"gsh/command"
	"gsh/common"
	"gsh/config"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

var isLocal = false
var baseSshCommand []string

func GetSelectFilesView(commandInfo *command.CommandInfo) common.DoView {
	var treeView = tview.NewTreeView()
	var rootDir string
	var err error

	if commandInfo.GetPreviousCommand().Host == nil {
		isLocal = true
		rootDir, err = os.Getwd()
		if err != nil {
			fmt.Println("Error:", err)
			return common.DoView{}
		}
	} else {
		isLocal = false
		rootDir = "~/"
		hostToUse := commandInfo.GetPreviousCommand().Host
		baseSshCommand = append(baseSshCommand, config.GetRuntimePah("ssh"))
		if hostToUse.GetPort() != "" {
			baseSshCommand = append(baseSshCommand, "-p", hostToUse.GetPort())
		}
		if hostToUse.User != "" {
			baseSshCommand = append(baseSshCommand, hostToUse.User+"@"+hostToUse.GetHostName())
		} else {
			baseSshCommand = append(baseSshCommand, hostToUse.GetHostName())
		}
	}
	rootNode := tview.NewTreeNode(rootDir).SetColor(tview.Styles.PrimaryTextColor)
	treeView.SetRoot(rootNode).SetCurrentNode(rootNode)
	populateTreeViewFile(rootNode, rootDir)
	treeView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyRight {
			node := treeView.GetCurrentNode()
			if isFolder(node) {
				expandNodeFile(node)
			}
		} else if event.Key() == tcell.KeyLeft {
			node := treeView.GetCurrentNode()
			if isFolder(node) {
				collapseNode(node)
				return nil
			}
		} else if event.Key() == tcell.KeyEnter {
			node := treeView.GetCurrentNode()
			if isFolder(node) {
				if node.IsExpanded() {
					collapseNode(node)
				} else {
					expandNodeFile(node)
				}
			} else {
				path := node.GetReference().(string)
				//fmt.Println("Selected:", path)
				command.SetValueOnLastCommand(path)
				currentCommand := command.GetLastCommand()
				if currentCommand.SubCommands != nil {
					nextCommand := currentCommand.SubCommands[0]
					command.PushCommand(nextCommand)
					command.DisplayFromCommand(nextCommand)
				} else {
					println("ERROR:No subcommands found for command:", currentCommand.Command)
					command.TerminateApp()
				}
			}
		} else if event.Rune() == 'q' {
			command.TerminateApp()
		} else if event.Key() == tcell.KeyEscape {
			command.DisplayFromCommand(command.PopCommand())
		}
		return event
	})
	rootNode.SetExpanded(true)
	doView := common.CreateMainView(nil, treeView, " "+commandInfo.Command+" ", "e=Edit, g=Froup f=Filter, c=Copy, v=Paste, q=Quit, esc=Back, enter=SSH to selected host.")
	return doView
}

func expandNodeFile(node *tview.TreeNode) {
	path := node.GetReference().(string)
	if len(node.GetChildren()) == 0 {
		populateTreeViewFile(node, path)
	} else {
		node.Expand()
	}
	node.SetExpanded(true)
}

func populateTreeViewFile(node *tview.TreeNode, path string) {
	entries, err := readDir(path) //	os.ReadDir(path)
	if err != nil {
		return
	}
	for _, entry := range entries {
		childNode := tview.NewTreeNode(entry.Name).SetReference(filepath.Join(path, entry.Name))
		if entry.IsDir {
			childNode.SetText(entry.Name + "/")
			childNode.SetColor(tview.Styles.SecondaryTextColor)
			//populateTreeView(childNode, filepath.Join(path, entry.Name()))
			childNode.SetExpanded(false)
		}
		node.AddChild(childNode)
	}
}

type DirItem struct {
	Name  string
	IsDir bool
}

func readDir(path string) ([]DirItem, error) {
	var dirItems []DirItem
	if isLocal {
		dirEntries, err := os.ReadDir(path)
		if err != nil {
			return dirItems, err
		}
		for _, dirEntry := range dirEntries {
			dirItems = append(dirItems, DirItem{Name: dirEntry.Name(), IsDir: dirEntry.IsDir()})
		}
	} else {
		osCommand := append(baseSshCommand, "ls -F "+path)
		cmd := exec.Command(osCommand[0], osCommand[1:]...)
		output, err := cmd.Output()
		if err == nil {
			entries := strings.Split(string(output), "\n")
			for _, entry := range entries {
				entry = strings.TrimSpace(entry)
				if entry == "" {
					continue
				}
				isDir := false
				name := entry
				if strings.HasSuffix(entry, "/") {
					isDir = true
					name = strings.TrimSuffix(entry, "/")
				} else if strings.HasSuffix(entry, "*") {
					name = strings.TrimSuffix(entry, "*")
				} else if strings.HasSuffix(entry, "@") {
					name = strings.TrimSuffix(entry, "@")
				} else if strings.HasSuffix(entry, "|") {
					name = strings.TrimSuffix(entry, "|")
				} else if strings.HasSuffix(entry, "=") {
					name = strings.TrimSuffix(entry, "=")
				}
				dirItems = append(dirItems, DirItem{Name: name, IsDir: isDir})
			}
		}
	}
	//ssh -p 2222 johndoe@localhost "ls -F ../.."
	return dirItems, nil
}
