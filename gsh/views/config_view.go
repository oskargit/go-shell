package views

import (
	"gsh/command"
	"gsh/common"
	"gsh/config"
	"sort"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func GetRuntimeConfigView(commandInfo *command.CommandInfo) *common.DoView {
	runtimeEnv := cloneRuntimeEnv(config.GetMainConfig())
	form := tview.NewForm().SetButtonsAlign(tview.AlignCenter).SetItemPadding(0)
	setupFieldsForRuntime(&runtimeEnv, form)
	form.
		AddButton("Validate", func() {
			runtimeEnv = config.ValidateRuntimeEnv(runtimeEnv)
			setupFieldsForRuntime(&runtimeEnv, form)
		}).
		AddButton("Save", func() {
			runtimeEnv = config.ValidateRuntimeEnv(runtimeEnv)
			config.UpdateRuntimeEnv(runtimeEnv)
			command.PopCommandAndSetFocusToPreviousCommandView()
		}).
		AddButton("Cancel", func() {
			command.PopCommandAndSetFocusToPreviousCommandView()
		})
	viewWidth := GetWidthFromForm(form, 5, 40)
	doView := CreateViewWithForm(" "+commandInfo.Command+" ", form, viewWidth, 19)
	doView.GetChildForm().SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			command.PopCommandAndSetFocusToPreviousCommandView()
		}
		return event
	})
	return doView
}

func cloneRuntimeEnv(mainConfig config.Config) config.RuntimeEnv {
	clone := config.RuntimeEnv{}
	clone.OsName = mainConfig.RuntimeEnv.OsName
	clone.AppInfo = make(map[string]config.AppInfo)
	for key, appInfo := range mainConfig.RuntimeEnv.AppInfo {
		clone.AppInfo[key] = appInfo
	}
	return clone
}

func setupFieldsForRuntime(runtimeEnv *config.RuntimeEnv, form *tview.Form) {
	form.Clear(false)
	keys := make([]string, 0, len(runtimeEnv.AppInfo))
	for key := range runtimeEnv.AppInfo {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	fieldWidth := 0 // 55
	addLabelLine(form, "OS name", fieldWidth, runtimeEnv.OsName)
	for _, key := range keys {
		appInfo := runtimeEnv.AppInfo[key]
		form.AddInputField(key, appInfo.Path, fieldWidth, nil, func(text string) {
			formItemIdx, _ := form.GetFocusedItemIndex()
			keyForItem := form.GetFormItem(formItemIdx).GetLabel()
			appInfoForItem := runtimeEnv.AppInfo[keyForItem]
			appInfoForItem.Path = text
			appInfoForItem.ErrorMessage = ""
			runtimeEnv.AppInfo[keyForItem] = appInfoForItem
		})
		message := "OK"
		if strings.TrimSpace(appInfo.ErrorMessage) != "" {
			message = appInfo.ErrorMessage
		}
		addLabelLine(form, " ->", fieldWidth, message)
	}
}

func GetLocationConfigView(commandInfo *command.CommandInfo) *common.DoView {
	location := cloneLocation(config.GetMainConfig())
	form := tview.NewForm().SetButtonsAlign(tview.AlignCenter).SetItemPadding(0)
	inputFieldWidth := 80
	setupFieldsForLocation(&location, form, inputFieldWidth)
	form.
		AddButton("Save", func() {
			location = config.ValidateLocation(location)
			config.UpdateLocation(location)
			command.PopCommandAndSetFocusToPreviousCommandView()
		}).
		AddButton("Cancel", func() {
			command.PopCommandAndSetFocusToPreviousCommandView()
		})
	viewWidth := GetWidthFromForm(form, 10, inputFieldWidth)
	doView := CreateViewWithForm(" "+commandInfo.Command+" ", form, viewWidth+10, 8)
	doView.GetChildForm().SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			command.PopCommandAndSetFocusToPreviousCommandView()
		}
		return event
	})
	return doView
}

func cloneLocation(mainConfig config.Config) config.Location {
	cloned := config.Location{}
	cloned.Urls = make(map[string]string)
	for key, url := range mainConfig.Location.Urls {
		cloned.Urls[key] = url
	}
	return cloned
}

func setupFieldsForLocation(location *config.Location, form *tview.Form, fieldWidth int) {
	form.Clear(false)
	keys := make([]string, 0, len(location.Urls))
	for key := range location.Urls {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		url := location.Urls[key]
		form.AddInputField(key, url, fieldWidth, nil, func(text string) {
			formItemIdx, _ := form.GetFocusedItemIndex()
			keyForItem := form.GetFormItem(formItemIdx).GetLabel()
			location.Urls[keyForItem] = text
		})
	}
}
