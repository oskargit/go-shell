package common

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type DoView struct {
	Title          string
	mainView       *tview.Primitive
	childTable     *tview.Table    // TODO Check using any here
	childTreeView  *tview.TreeView // TODO Check using any here
	childForm      *tview.Form     // TODO Check using any here
	messageBar     *tview.TextView
	commandTextBar *tview.TextView
}

func CreateWithTable(title string, mainView *tview.Primitive, table *tview.Table) *DoView {
	var doView DoView
	doView.Title = title
	doView.mainView = mainView
	doView.childTable = table
	return &doView
}

func CreateWithTreeView(title string, mainView *tview.Primitive, treeView *tview.TreeView) *DoView {
	var doView DoView
	doView.Title = title
	doView.mainView = mainView
	doView.childTreeView = treeView
	return &doView
}

func CreateWithForm(title string, mainView *tview.Primitive, childForm *tview.Form) *DoView {
	var doView DoView
	doView.Title = title
	doView.mainView = mainView
	doView.childForm = childForm
	return &doView
}

func CreateMainView(table *tview.Table, treeView *tview.TreeView, title string, commandBarText string) *DoView {
	var doView *DoView
	commandBarView := CreateCommandTextBar(commandBarText)
	messageBarView := createMessageBar()
	if table != nil {
		mainView := tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(table, 0, 1, false).
			AddItem(commandBarView, 1, 1, false).
			AddItem(messageBarView, 1, 1, false)
		var p tview.Primitive
		p = mainView
		doView = CreateWithTable(title, &p, table)
	} else if treeView != nil {
		mainView := tview.NewFlex().
			SetDirection(tview.FlexRow).
			AddItem(treeView, 0, 1, false).
			AddItem(CreateCommandTextBar(commandBarText), 1, 1, true).
			AddItem(messageBarView, 1, 1, false)
		var p tview.Primitive
		p = mainView
		doView = CreateWithTreeView(title, &p, treeView)
	}
	doView.commandTextBar = commandBarView
	doView.messageBar = messageBarView

	return doView
}

func CreateTestView() *DoView {
	var doView DoView
	doView.Title = "Dummy"
	var p tview.Primitive
	p = tview.NewFlex()
	doView.mainView = &p
	doView.childTable = tview.NewTable()
	return &doView
}

func SetSubtitle(doView DoView, subtitle string) {
	if doView.childTable != nil {
		doView.childTable.SetTitle(doView.Title + ":" + subtitle)
	} else if doView.childTreeView != nil {
		doView.childTreeView.SetTitle(doView.Title + ":" + subtitle)
	}
}

func CreateCommandTextBar(text string) *tview.TextView {
	panel := tview.NewTextView().
		SetLabel("Commands: ").
		SetText(text).
		SetTextAlign(tview.AlignLeft).
		SetDynamicColors(true).
		SetRegions(true).
		SetWrap(true)
	return panel
}

func createMessageBar() *tview.TextView {
	panel := tview.NewTextView().
		SetText("").
		SetLabel("Message: ").
		SetTextAlign(tview.AlignLeft).
		SetDynamicColors(false).
		SetTextColor(tcell.ColorGreen).
		SetRegions(true).
		SetWrap(true)
	return panel
}

func (doView DoView) GetFocusView() tview.Primitive {
	if doView.childTable != nil {
		return doView.childTable
	} else if doView.childTreeView != nil {
		return doView.childTreeView
	} else if doView.childForm != nil {
		return doView.childForm
	}
	panic("No focus view found")
}

func (doView *DoView) IsFullscreen() bool {
	if doView.childForm != nil {
		return false
	}
	return true
}

func (doView DoView) GetMainView() *tview.Primitive {
	return doView.mainView
}

func (doView DoView) GetChildTable() *tview.Table {
	return doView.childTable
}

func (doView DoView) GetChildForm() *tview.Form {
	return doView.childForm
}

func (doView DoView) GetChildTreeView() *tview.TreeView {
	return doView.childTreeView
}

func (doView DoView) SetMessage(message string) {
	doView.messageBar.SetText(message)
}

func (doView DoView) GetMessageBar() *tview.TextView {
	return doView.messageBar
}
