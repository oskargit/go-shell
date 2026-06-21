package command

import "github.com/rivo/tview"

// MockDisplay implements Display for use in tests. It records calls
// and never starts a real terminal UI.
type MockDisplay struct {
	StopCalled bool
	RunCalled  bool
}

func (m *MockDisplay) SetRoot(root tview.Primitive, fullscreen bool) *tview.Application {
	application := tview.Application{}
	return &application
}

func (m *MockDisplay) SetFocus(p tview.Primitive) *tview.Application {
	return nil
}

func (m *MockDisplay) Stop() {
	m.StopCalled = true
}

func (m *MockDisplay) Run() error {
	m.RunCalled = true
	return nil
}
