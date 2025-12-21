package common

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type DoView struct {
	Title          string
	View           tview.Primitive
	Table          *tview.Table    // TODO Check using any here
	TreeView       *tview.TreeView // TODO Check using any here
	Form           *tview.Form     // TODO Check using any here
	MessageBar     *tview.TextView
	CommandTextBar *tview.TextView
}

func CreateMainView(table *tview.Table, treeView *tview.TreeView, title string, commandBarText string) DoView {
	var doView DoView
	doView.CommandTextBar = CreateCommandTextBar(commandBarText)
	doView.MessageBar = createMessageBar()
	doView.Title = title
	if table != nil {
		doView.View = tview.NewFlex().
			SetDirection(tview.FlexRow).
			AddItem(table, 0, 1, false).
			AddItem(doView.CommandTextBar, 1, 1, false).
			AddItem(doView.MessageBar, 1, 1, false)
		table.SetBorder(true).SetTitle(doView.Title)
		//		doView.MessageBar.SetTextAlign(tview.AlignCenter).SetLabel("YYYYYYYYYYYYY")
		doView.Table = table
	} else if treeView != nil {
		doView.View = tview.NewFlex().
			SetDirection(tview.FlexRow).
			AddItem(treeView, 0, 1, false).
			AddItem(doView.CommandTextBar, 1, 1, true).
			AddItem(doView.MessageBar, 1, 1, false)
		treeView.SetBorder(true).SetTitle(doView.Title)
		doView.TreeView = treeView
	}

	return doView
}

func SetSubtitle(doView DoView, subtitle string) {
	if doView.Table != nil {
		doView.Table.SetTitle(doView.Title + ":" + subtitle)
	} else if doView.TreeView != nil {
		doView.TreeView.SetTitle(doView.Title + ":" + subtitle)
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
	if doView.Table != nil {
		return doView.Table
	} else if doView.TreeView != nil {
		return doView.TreeView
	} else if doView.Form != nil {
		return doView.Form
	}
	panic("No focus view found")
}
