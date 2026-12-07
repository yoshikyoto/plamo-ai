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
	if len(rows) != 7 || !strings.Contains(rows[5], "日本語の下書き") || rows[6] != chatInputHelp {
		t.Fatalf("expected the draft and key help at the bottom of the screen, got %q", rows)
	}
	if !model.input.Focused() || !strings.Contains(rows[0], "モデル plamo-test") {
		t.Fatal("model name or input focus was lost")
	}
}

// TestChatScreenSendsMultilinePrompt は改行キーを使った本文が一度の送信で渡ることを確認します。
func TestChatScreenSendsMultilinePrompt(t *testing.T) {
	var prompts []string
	model := newChatScreen(t.Context(), "plamo-test", func(_ context.Context, prompt string) (string, error) {
		prompts = append(prompts, prompt)
		return "応答", nil
	}, nil)
	model.Init()
	model.Update(tea.WindowSizeMsg{Width: 40, Height: 10})
	model.Update(tea.KeyPressMsg{Code: '最', Text: "最初の行"})
	model.Update(tea.KeyPressMsg{Code: 'j', Mod: tea.ModCtrl})
	if model.waiting || model.input.Value() != "最初の行\n" {
		t.Fatalf("Ctrl+J did not insert a newline: %q", model.input.Value())
	}
	model.Update(tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModShift})
	if model.waiting || model.input.Value() != "最初の行\n\n" {
		t.Fatalf("Shift+Enter did not insert a newline: %q", model.input.Value())
	}
	model.Update(tea.KeyPressMsg{Code: '次', Text: "次の行"})
	_, request := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if request == nil {
		t.Fatal("Enter did not schedule a request")
	}
	model.Update(request())
	if !slices.Equal(prompts, []string{"最初の行\n\n次の行"}) {
		t.Fatalf("expected one request with both lines and the blank line, got %q", prompts)
	}
	if !strings.Contains(model.history.GetContent(), "> 最初の行\n  \n  次の行") || model.input.Height() != 1 || model.input.Value() != "" {
		t.Fatal("the submitted draft was not moved to the conversation")
	}
}

// TestChatScreenEditsPastedPrompt は表示範囲を超える下書きを編集できることを確認します。
func TestChatScreenEditsPastedPrompt(t *testing.T) {
	var sentPrompt string
	model := newChatScreen(t.Context(), "plamo-test", func(_ context.Context, prompt string) (string, error) {
		sentPrompt = prompt
		return "応答", nil
	}, nil)
	model.Init()
	model.Update(tea.WindowSizeMsg{Width: 40, Height: 8})
	for index := range 25 {
		model.appendMessage(fmt.Sprintf("応答 %d", index))
	}
	model.Update(tea.KeyPressMsg{Code: tea.KeyPgUp})
	readingOffset := model.history.YOffset()
	model.Update(tea.PasteMsg{Content: "一行目\r\n\r\n三行目\r\n四行目\r\n五行目\r\n六行目"})
	if model.waiting || model.input.Value() != "一行目\n\n三行目\n四行目\n五行目\n六行目" {
		t.Fatalf("paste did not retain the draft lines: %q", model.input.Value())
	}
	if model.history.YOffset() != readingOffset || model.history.Height() < 1 {
		t.Fatal("the growing draft displaced the conversation")
	}
	rows := strings.Split(ansi.Strip(model.View().Content), "\n")
	if len(rows) != 8 || !strings.Contains(rows[6], "六行目") {
		t.Fatalf("expected the viewport to show the final draft line, got %q", rows)
	}
	model.Update(tea.WindowSizeMsg{Width: 18, Height: 4})
	rows = strings.Split(ansi.Strip(model.View().Content), "\n")
	if len(rows) != 4 || !strings.Contains(rows[3], "六行目") {
		t.Fatalf("expected the cursor line to remain visible after resizing, got %q", rows)
	}
	model.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	model.Update(tea.KeyPressMsg{Code: '!', Text: "!"})
	_, request := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if request == nil {
		t.Fatal("Enter did not schedule a request")
	}
	model.Update(request())
	if sentPrompt != "一行目\n\n三行目\n四行目\n五行目!\n六行目" {
		t.Fatalf("expected all edited lines to be sent, got %q", sentPrompt)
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
	model.input.SetValue("\n　 \n")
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
