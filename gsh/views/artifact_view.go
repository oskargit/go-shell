package views

import (
	"fmt"
	"gsh/command"
	"gsh/common"
	"gsh/config"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"golang.org/x/net/html"
)

func ShowAndSelectArtifact(application *tview.Application, url *url.URL, suffixAllowed string, doView *common.DoView, eventFunc func(event *tcell.EventKey, selectedResource *url.URL)) {
	pages := tview.NewPages()
	var treeView = tview.NewTreeView()
	setupArtifactTree(treeView, nil, url.String(), suffixAllowed, eventFunc)
	treeView.SetBorder(true).SetTitle(" Select ").SetTitleAlign(tview.AlignCenter)
	pages.
		AddPage("background", *doView.GetMainView(), true, true).
		AddPage("modal", *CreateModal(treeView, 80, 22), true, true)
	application.SetRoot(pages, true).SetFocus(treeView)
	//if err := application.SetRoot(pages, true).Run(); err != nil {
	//	panic(err)
	//}
}

func CreateArtifactView(commandInfo *command.CommandInfo) *common.DoView {
	doView := common.CreateMainView(nil, tview.NewTreeView(), " "+commandInfo.Command+" ", "q=Quit, esc=Back, enter=Select artifact.")
	rootUrl, err := config.GetLocationRemoteHosts()
	if err != nil {
		doView.MessageBar.SetText("Error: " + err.Error())
		return doView
	}
	setupArtifactTree(doView.GetChildTreeView(), doView.MessageBar, rootUrl.String(), "", func(event *tcell.EventKey, selectedNode *url.URL) {
		if event.Key() == tcell.KeyEnter {
			command.SetValueOnLastCommand(selectedNode.String())
			currentCommand := command.GetLastCommand()
			if currentCommand.SubCommands != nil {
				nextCommand := currentCommand.SubCommands[0]
				command.PushCommand(nextCommand)
				command.DisplayFromCommand(nextCommand)
			} else {
				command.ExecuteCommand()
			}
		} else if event.Rune() == 'q' {
			command.TerminateApp()
		} else if event.Key() == tcell.KeyEscape {
			command.DisplayFromCommand(command.PopCommand())
		}
	})
	return doView
}

func GetBrowseArtifactView(commandInfo *command.CommandInfo) *common.DoView {
	doView := common.CreateMainView(nil, tview.NewTreeView(), " "+commandInfo.Command+" ", "q=Quit, esc=Back, enter=Select artifact.")
	// Fetch artifactory URLs from config and display selection
	// Display tree view for selected URL.
	return doView
}

func setupArtifactTree(treeView *tview.TreeView, messageBar *tview.TextView, rootUrl, suffixAllowed string, eventFunc func(event *tcell.EventKey, selectedNode *url.URL)) {
	rootNode := tview.NewTreeNode(rootUrl).SetColor(tview.Styles.PrimaryTextColor)
	rootNode.SetExpanded(true).
		SetColor(tview.Styles.PrimaryTextColor).
		SetSelectable(false)
	treeView.SetRoot(rootNode).SetCurrentNode(rootNode)
	var err = populateTreeViewArtifact(rootNode, rootUrl, suffixAllowed)
	if err != nil {
		if messageBar != nil {
			messageBar.SetText(err.Error())
		}
		treeView.GetRoot().ClearChildren()
		treeView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
			eventFunc(event, nil)
			return event
		})
	} else {
		treeView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
			if event.Key() == tcell.KeyRight {
				node := treeView.GetCurrentNode()
				if isFolder(node) {
					expandNodeArtifact(node, suffixAllowed)
				}
			} else if event.Key() == tcell.KeyLeft {
				node := treeView.GetCurrentNode()
				if isFolder(node) {
					collapseNode(node)
					return nil
				}
			} else if event.Key() == tcell.KeyEnter {
				node := treeView.GetCurrentNode()
				if isFolderArtifactory(node, suffixAllowed) {
					if node.IsExpanded() {
						collapseNode(node)
					} else {
						expandNodeArtifact(node, suffixAllowed)
					}
				} else {
					path := node.GetReference().(string)
					urlSelected, _ := url.Parse(path)
					//rootUrl.URL.Path = path
					eventFunc(event, urlSelected)
				}
			} else {
				eventFunc(event, nil)
			}
			return event
		})
	}
}

func isFolderArtifactory(node *tview.TreeNode, suffixAllowed string) bool {
	//if suffixAllowed == "" || strings.HasSuffix(node.GetText(), suffixAllowed) {
	if node.GetChildren() != nil {
		return true
	}
	return false
}

func expandNodeArtifact(node *tview.TreeNode, suffixAllowed string) {
	path := node.GetReference().(string)
	if len(node.GetChildren()) == 0 {
		populateTreeViewArtifact(node, path, suffixAllowed)
	} else {
		node.Expand()
	}
	node.SetExpanded(true)
}

//func getAuthHeader() string {
//	auth := username + ":" + password
//	encodedAuth := base64.StdEncoding.EncodeToString([]byte(auth))
//	authHeader := "Basic " + encodedAuth
//	return authHeader
//}

func populateTreeViewArtifact(node *tview.TreeNode, url, suffixAllowed string) error {
	client := &http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}
	//	req.SetBasicAuth(config.Username, config.Password)
	//req.Header.Set("Authorization", getAuthHeader())
	// Send GET request
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}
	// Read response body
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}
	// Parse the HTML
	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		fmt.Println("Error parsing HTML:", err)
		return err
	}
	var list []string
	traverse(doc, &list)

	// Response body
	/*
		<!DOCTYPE html>
		<html>
		<head><meta name="robots" content="noindex" />
		<title>Index of RPM/</title>
		</head>
		<body>
		<h1>Index of RPM/</h1>
		<pre>Name  Last modified      Size</pre><hr/>
		<pre><a href="app/">app/</a>   09-Mar-2025 09:35    -
		<a href="cus/">cus/</a>   09-Mar-2025 09:38    -
		</pre>
		<hr/><address style="font-size:small;">Artifactory/7.104.10 Server</address></body></html>
	*/
	for _, name := range list {
		if suffixAllowed == "" || strings.HasSuffix(name, suffixAllowed) {
			var newUrl string
			if strings.HasPrefix(name, "./") {
				name = name[2:]
			}
			childNode := tview.NewTreeNode(name)
			if strings.Contains(name, "/") {
				childNode.SetColor(tview.Styles.SecondaryTextColor)
				childNode.SetExpanded(false)
			}
			newUrl = url + "/" + name
			childNode.SetReference(newUrl)
			node.AddChild(childNode)
		}
	}
	defer resp.Body.Close()
	return nil
}

func traverse(n *html.Node, list *[]string) {
	if n.Type == html.ElementNode {
		if n.Data == "a" {
			for _, a := range n.Attr {
				if a.Key == "href" && a.Val != "../" {
					*list = append(*list, a.Val)
				}
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		traverse(c, list)
	}
}
