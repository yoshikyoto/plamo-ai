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

// TestChatScreenScroll は会話をスクロールしても入力欄や下書きが保持されることを確認します。
func TestChatScreenScroll(t *testing.T) {
	model := newChatScreen(t.Context(), "plamo-test", nil, nil)
	model.Init()
	model.Update(tea.WindowSizeMsg{Width: 40, Height: 9})
	for index := range 25 {
		model.appendMessage(fmt.Sprintf("応答 %d", index))
	}
	model.input.SetValue("日本語の下書き")
	if !model.history.AtBottom() {
		t.Fatal("conversation did not follow new responses")
	}
	bottom := model.history.YOffset()
	model.Update(tea.KeyPressMsg{Code: tea.KeyPgUp})
	pageOffset := model.history.YOffset()
	if pageOffset >= bottom {
		t.Fatalf("Page Up did not scroll back: offset = %d, originally %d", pageOffset, bottom)
	}
	model.Update(tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	readingOffset := model.history.YOffset()
	if readingOffset >= pageOffset {
		t.Fatalf("mouse wheel did not scroll back: offset = %d, originally %d", readingOffset, pageOffset)
	}
	model.Update(chatResponse{text: "表示を待っていた新しい応答"})
	if model.history.YOffset() != readingOffset {
		t.Fatal("new response moved the scroll position while reading earlier messages")
	}
	for range 25 {
		model.Update(tea.KeyPressMsg{Code: tea.KeyPgDown})
	}
	if !model.history.AtBottom() || !strings.Contains(model.history.View(), "新しい応答") {
		t.Fatal("Page Down did not reveal the newest response")
	}

	model.Update(tea.WindowSizeMsg{Width: 32, Height: 7})
	view := model.View()
	rows := strings.Split(ansi.Strip(view.Content), "\n")
	if len(rows) != 7 || !strings.Contains(rows[len(rows)-1], "日本語の下書き") {
		t.Fatalf("expected the draft on the final screen row, got %q", rows)
	}
	if !model.input.Focused() || !strings.Contains(rows[0], "モデル plamo-test") {
		t.Fatal("model name or input focus was lost")
	}
}

// TestChatScreenSendsWithoutBlocking は送信中に入力を編集でき、エラーの後も送信できることを確認します。
func TestChatScreenSendsWithoutBlocking(t *testing.T) {
	apiError := errors.New(`{"error":"Too many requests"}`)
	var prompts []string
	var reportedErrors []error
	model := newChatScreen(t.Context(), "plamo-test", func(_ context.Context, prompt string) (string, error) {
		prompts = append(prompts, prompt)
		if len(prompts) == 1 {
			return "", apiError
		}
		return "次の応答", nil
	}, func(err error) {
		reportedErrors = append(reportedErrors, err)
	})
	model.Init()
	model.Update(tea.WindowSizeMsg{Width: 55, Height: 8})
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	model.input.SetValue("　 ")
	if _, command := model.Update(enter); command != nil {
		t.Fatal("blank input produced a command")
	}
	model.input.SetValue("最初の質問")
	_, firstRequest := model.Update(enter)
	if firstRequest == nil || len(prompts) != 0 || !model.waiting {
		t.Fatal("submission should schedule the request before starting it")
	}
	model.input.SetValue("次の質問")
	if _, command := model.Update(enter); command != nil || model.input.Value() != "次の質問" {
		t.Fatal("submission during a request did not preserve the draft")
	}
	model.Update(firstRequest())
	if model.waiting || len(reportedErrors) != 1 || reportedErrors[0] != apiError || !strings.Contains(model.history.GetContent(), apiError.Error()) {
		t.Fatal("API error was not reported and shown in the conversation")
	}
	_, secondRequest := model.Update(enter)
	if secondRequest == nil {
		t.Fatal("the next request was not scheduled after an API error")
	}
	model.Update(secondRequest())
	if !slices.Equal(prompts, []string{"最初の質問", "次の質問"}) || !strings.Contains(model.history.GetContent(), "次の応答") {
		t.Fatalf("unexpected prompts or history: %q, %q", prompts, model.history.GetContent())
	}
}
