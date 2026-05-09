package views

import (
	"gsh/common"
	"os"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func CreateModal(form tview.Primitive, width, height int) *tview.Primitive {
	var modalView tview.Primitive
	modalView = tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(form, height, 1, true).
			AddItem(nil, 0, 1, false), width, 1, true).
		AddItem(nil, 0, 1, false)
	return &modalView
}

func Contains(arr []string, item string) bool {
	for _, v := range arr {
		if v == item {
			return true
		}
	}
	return false
}

func CreateView(title string, table *tview.Table, width, height int) *common.DoView {
	//	var doView common.DoView
	//	doView.View = CreateModal(table, width, height)
	//	doView.Title = title
	//	doView.childTable = table
	doView := common.CreateWithTable(title, CreateModal(table, width, height), table)
	table.SetBorder(true).SetTitle(title)
	return doView
}

func CreateViewWithForm(title string, form *tview.Form, width, height int) *common.DoView {
	//	var doView common.DoView
	//	doView.View = CreateModal(form, width, height)
	//	doView.Title = title
	//	doView.childTable = nil
	//	doView.Form = form
	doView := common.CreateWithForm(title, CreateModal(form, width, height), form)
	form.SetBorder(true).SetTitle(title)
	return doView
}

func collapseNode(node *tview.TreeNode) {
	node.Collapse()
	node.SetExpanded(false)
}

func isFolder(node *tview.TreeNode) bool {
	if node.GetColor() == tview.Styles.SecondaryTextColor {
		return true
	}
	return false
}

func addLabelLine(form *tview.Form, label string, fieldWidth int, value string) *tview.Form {
	form.AddInputField(label, value, fieldWidth, nil, nil)
	form.GetFormItem(form.GetFormItemCount()-1).
		SetFormAttributes(fieldWidth, tview.Styles.PrimitiveBackgroundColor, tview.Styles.PrimitiveBackgroundColor, tview.Styles.PrimaryTextColor, tview.Styles.PrimitiveBackgroundColor).
		SetDisabled(true)
	return form
}

func addLabelArea(form *tview.Form, name string, fieldWidth int, fieldHeight int, value string) *tview.Form {
	form.AddTextView(name, value, fieldWidth, fieldHeight, true, false)
	form.GetFormItem(form.GetFormItemCount()-1).
		SetFormAttributes(fieldWidth, tview.Styles.PrimitiveBackgroundColor, tview.Styles.PrimitiveBackgroundColor, tview.Styles.PrimaryTextColor, tview.Styles.PrimitiveBackgroundColor).
		SetDisabled(true)
	return form
}

func GetWidthFromForm(form *tview.Form, minLabelWidth, minValueWidth int) int {
	maxLabelWidth := minLabelWidth
	maxValueWidth := minValueWidth
	for i := 0; i < form.GetFormItemCount(); i++ {
		width := len(form.GetFormItem(i).GetLabel())
		if width > maxLabelWidth {
			maxLabelWidth = width
		}
		width = len(form.GetFormItem(i).(*tview.InputField).GetText())
		if width > maxValueWidth {
			maxValueWidth = width
		}
	}
	return maxLabelWidth + maxValueWidth
}

// ShowYesNoDialog displays a centered modal with a message and Yes/No buttons.
// - app: the tview application
// - root: the current root primitive to restore after closing
// - title: modal title
// - message: message shown to the user
// - onYes / onNo: callbacks (may be nil)
func ShowYesNoDialog(app *tview.Application, doViewParent *common.DoView, title, message string, onYes, onNo func()) {
	// Message area
	txt := tview.NewTextView().
		SetTextAlign(tview.AlignLeft).
		SetText(message).
		SetDynamicColors(true)

	// Form with Yes / No
	form := tview.NewForm().
		AddButton("Yes", func() {
			if onYes != nil {
				onYes()
			}
			app.SetRoot(*doViewParent.GetMainView(), true).SetFocus(doViewParent.GetFocusView())
		}).
		AddButton("No", func() {
			if onNo != nil {
				onNo()
			}
			app.SetRoot(*doViewParent.GetMainView(), true).SetFocus(doViewParent.GetFocusView())
		}).
		SetButtonsAlign(tview.AlignCenter)

	// Layout: message above the buttons
	form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape && onNo != nil {
			onNo()
			app.SetRoot(*doViewParent.GetMainView(), true).SetFocus(doViewParent.GetFocusView())
		}
		return event
	})
	flex := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(txt, 0, 1, false).
		AddItem(form, 3, 0, true)

	// Wrap in a modal (uses existing CreateModal helper from the project)
	modal := CreateModal(flex, 60, 7)
	flex.SetBorder(true).SetTitle(title)
	pages := tview.NewPages().
		AddPage("background", *doViewParent.GetMainView(), true, true).
		AddPage("modal", *modal, true, true)

	// Show modal
	// If your app is already running, use SetRoot(...) and return; Run() will block if called here.
	// This project often calls SetRoot(...).Run() for modal flows; use SetRoot when the app loop is active.
	app.SetRoot(pages, true).SetFocus(form)
	//if err := app.SetRoot(pages, true).Run(); err != nil {
	//	// fallback: just set doViewParent and focus
	//	app.SetRoot(pages, true).SetFocus(form)
	//}
}

// ShowEnterTextDialog displays a centered modal with a message and Yes/No buttons.
// - app: the tview application
// - root: the current root primitive to restore after closing
// - title: modal title
// - message: message shown to the user
// - onYes / onNo: callbacks (may be nil)
func ShowEnterTextDialog(app *tview.Application, doViewParent *common.DoView, title, label, value string, onOk func(selectedValue string), onCancel func()) {
	var selectedValue string
	fieldWidth := 40
	form := tview.NewForm().
		AddInputField(label, value, fieldWidth, nil, func(text string) {
			selectedValue = text
		}).
		AddButton("Ok", func() {
			if onOk != nil {
				onOk(selectedValue)
			}
			app.SetRoot(*doViewParent.GetMainView(), true).SetFocus(doViewParent.GetFocusView())
		}).
		AddButton("Cancel", func() {
			if onCancel != nil {
				onCancel()
			}
			app.SetRoot(*doViewParent.GetMainView(), true).SetFocus(doViewParent.GetFocusView())
		}).
		SetButtonsAlign(tview.AlignCenter)

	form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape && onCancel != nil {
			onCancel()
		}
		return event
	})
	flex := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(form, 0, 1, true)

	modal := CreateModal(flex, fieldWidth+10, 7)
	flex.SetBorder(true).SetTitle(title)
	pages := tview.NewPages().
		AddPage("background", *doViewParent.GetMainView(), true, true).
		AddPage("modal", *modal, true, true)
	app.SetRoot(pages, true).SetFocus(form)
	//if err := app.SetRoot(pages, true).Run(); err != nil {
	//	// fallback: just set doViewParent and focus
	//	app.SetRoot(pages, true).SetFocus(form)
	//}
}

func ShowLoginDialog(app *tview.Application, doViewParent *common.DoView, onOk func(user, password string), onCancel func()) {
	fieldWidth := 40
	user := os.Getenv("USER")
	password := ""
	form := tview.NewForm().
		AddInputField("User", user, fieldWidth, nil, func(text string) {
			user = text
		}).
		AddPasswordField("Password", password, fieldWidth, 0, func(text string) {
			password = text
		}).
		AddButton("Ok", func() {
			if onOk != nil {
				onOk(user, password)
			}
			app.SetRoot(*doViewParent.GetMainView(), doViewParent.IsFullscreen()).SetFocus(doViewParent.GetFocusView())
		}).
		AddButton("Cancel", func() {
			if onCancel != nil {
				onCancel()
			}
			app.SetRoot(*doViewParent.GetMainView(), doViewParent.IsFullscreen()).SetFocus(doViewParent.GetFocusView())
		}).
		SetButtonsAlign(tview.AlignCenter)

	form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape && onCancel != nil {
			onCancel()
		}
		return event
	})
	flex := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(form, 0, 1, true)

	modal := CreateModal(flex, fieldWidth+14, 9)
	flex.SetBorder(true).SetTitle("Enter credentials.")
	pages := tview.NewPages().
		AddPage("background", *doViewParent.GetMainView(), true, true).
		AddPage("modal", *modal, true, true)
	app.SetRoot(pages, true).SetFocus(form)
	//if err := app.SetRoot(pages, true).Run(); err != nil {
	//	// fallback: just set doViewParent and focus
	//	app.SetRoot(pages, true).SetFocus(form)
	//}
}
