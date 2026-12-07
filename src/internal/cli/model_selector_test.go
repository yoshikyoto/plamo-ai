package cli

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// TestChatScreenModelSelectorFlow は /model による選択 UI の表示、移動、決定、キャンセルを確認します。
func TestChatScreenModelSelectorFlow(t *testing.T) {
	models := []string{"plamo-3.1-prime", "plamo-2.1-prime", "plamo-2.0-prime"}
	var selectedHistory []string
	model := newChatScreenWithModelSelection(
		t.Context(),
		"plamo-2.1-prime",
		func() []string { return models },
		func(modelID string) error {
			selectedHistory = append(selectedHistory, modelID)
			return nil
		},
		func(_ context.Context, _ string) (string, error) {
			t.Fatal("/model should not be sent as a chat prompt")
			return "", nil
		},
		nil,
	)
	model.Init()
	model.Update(tea.WindowSizeMsg{Width: 60, Height: 10})

	// /model を入力して選択 UI を開く。
	model.input.SetValue("/model")
	model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !model.selectingModel {
		t.Fatal("/model did not open model selector")
	}
	if model.input.Value() != "" {
		t.Errorf("input was not cleared after /model: %q", model.input.Value())
	}

	viewContent := ansi.Strip(model.View().Content)
	if !strings.Contains(viewContent, "モデルを選択（現在: plamo-2.1-prime）") {
		t.Errorf("missing selector heading: %q", viewContent)
	}
	if !strings.Contains(viewContent, "> plamo-2.1-prime  (選択中)") {
		t.Errorf("cursor should start on current model: %q", viewContent)
	}
	if !strings.Contains(viewContent, modelSelectorHelp) {
		t.Errorf("missing selector help: %q", viewContent)
	}

	// k で上へ移動し、Esc でキャンセルする。
	model.Update(tea.KeyPressMsg{Code: 'k', Text: "k"})
	if model.selector.selectedID() != "plamo-3.1-prime" {
		t.Fatalf("k did not move cursor up: got %q", model.selector.selectedID())
	}
	model.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if model.selectingModel {
		t.Fatal("Esc did not close model selector")
	}
	if model.modelID != "plamo-2.1-prime" || len(selectedHistory) != 0 {
		t.Fatalf("Esc should not change model: current=%q, history=%v", model.modelID, selectedHistory)
	}

	// 再度 /model を開き、j で下へ移動して Enter で決定する。
	model.input.SetValue("/model")
	model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
	if model.selector.selectedID() != "plamo-2.0-prime" {
		t.Fatalf("j did not move cursor down: got %q", model.selector.selectedID())
	}
	model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if model.selectingModel {
		t.Fatal("Enter did not close model selector")
	}
	if model.modelID != "plamo-2.0-prime" {
		t.Errorf("modelID = %q, want plamo-2.0-prime", model.modelID)
	}
	if !slices.Equal(selectedHistory, []string{"plamo-2.0-prime"}) {
		t.Errorf("selectedHistory = %v, want [plamo-2.0-prime]", selectedHistory)
	}
	if !strings.Contains(model.history.GetContent(), "モデルを plamo-2.0-prime に切り替えました") {
		t.Errorf("history missing switch notice: %q", model.history.GetContent())
	}

	// 同じモデルを選択した場合は再保存も通知もしない。
	model.input.SetValue("/model")
	model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if len(selectedHistory) != 1 {
		t.Errorf("selecting same model should not call selectModel again: %v", selectedHistory)
	}
}

// TestChatScreenModelSelectorSaveErrorAndScroll は保存失敗時のエラー報告とスクロールを確認します。
func TestChatScreenModelSelectorSaveErrorAndScroll(t *testing.T) {
	models := make([]string, 0, 12)
	for index := range 12 {
		models = append(models, fmt.Sprintf("plamo-model-%02d", index))
	}
	saveError := errors.New("permission denied")
	var reportedErrors []error
	model := newChatScreenWithModelSelection(
		t.Context(),
		models[0],
		func() []string { return models },
		func(string) error { return saveError },
		nil,
		func(err error) { reportedErrors = append(reportedErrors, err) },
	)
	model.Init()
	model.Update(tea.WindowSizeMsg{Width: 48, Height: 7})

	model.input.SetValue("/model")
	model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})

	// Page Down とマウスホイールでスクロールできることを確認する。
	model.Update(tea.KeyPressMsg{Code: tea.KeyPgDown})
	if model.selector.offset == 0 {
		t.Fatal("Page Down did not scroll model list")
	}
	afterPageDown := model.selector.cursor
	model.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if model.selector.cursor <= afterPageDown {
		t.Fatal("mouse wheel down did not move cursor")
	}
	model.Update(tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	if model.selector.cursor != afterPageDown {
		t.Fatalf("mouse wheel up cursor = %d, want %d", model.selector.cursor, afterPageDown)
	}

	// Enter で選択した際、保存失敗してもモデルは切り替わりエラーが報告される。
	targetModelID := model.selector.selectedID()
	model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if model.modelID != targetModelID {
		t.Errorf("modelID = %q, want %q", model.modelID, targetModelID)
	}
	if len(reportedErrors) != 1 || !errors.Is(reportedErrors[0], saveError) {
		t.Errorf("reportedErrors = %v, want [%v]", reportedErrors, saveError)
	}
	if !strings.Contains(model.history.GetContent(), "エラー "+saveError.Error()) {
		t.Errorf("history missing save error: %q", model.history.GetContent())
	}

	// 選択 UI 表示中の Ctrl+C は終了コマンドを返す。
	model.input.SetValue("/model")
	model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	_, command := model.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if command == nil {
		t.Fatal("Ctrl+C in model selector did not return quit command")
	}
}
