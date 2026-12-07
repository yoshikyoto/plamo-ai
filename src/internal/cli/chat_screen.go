package cli

import (
	"context"
	"fmt"
	"io"
	"strings"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/session"
)

// chatResponse はチャット送信の完了を画面に伝えます。
type chatResponse struct {
	text string
	err  error
}

// chatScreen は対話画面の会話履歴、入力欄、送信中の状態を保持します。
type chatScreen struct {
	ctx         context.Context
	modelID     string
	sendMessage func(context.Context, string) (string, error)
	reportError func(error)
	input       textinput.Model
	history     viewport.Model
	messages    []string
	width       int
	height      int
	waiting     bool
}

// runChatScreen は端末を使う対話モードを実行します。
func runChatScreen(ctx context.Context, input io.Reader, output io.Writer, reportError func(error), chatSession *session.Session) error {
	chatContext, cancel := context.WithCancel(ctx)
	defer cancel()
	model := newChatScreen(chatContext, chatSession.SelectedModelID(), chatSession.SendMessage, reportError)
	program := tea.NewProgram(model, tea.WithInput(input), tea.WithOutput(output), tea.WithContext(chatContext))
	if _, err := program.Run(); err != nil {
		return fmt.Errorf("対話画面を実行できませんでした（%w）", err)
	}
	return nil
}

// newChatScreen は初期モデルで空の対話画面を準備します。
func newChatScreen(ctx context.Context, modelID string, sendMessage func(context.Context, string) (string, error), reportError func(error)) *chatScreen {
	history := viewport.New()
	history.SoftWrap = true
	history.FillHeight = true
	history.MouseWheelEnabled = true
	return &chatScreen{
		ctx:         ctx,
		modelID:     modelID,
		sendMessage: sendMessage,
		reportError: reportError,
		input:       textinput.New(),
		history:     history,
	}
}

// Init は入力欄にフォーカスを合わせます。
func (model *chatScreen) Init() tea.Cmd {
	return model.input.Focus()
}

// Update は端末操作とチャットの応答を処理します。
func (model *chatScreen) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch event := message.(type) {
	case tea.WindowSizeMsg:
		model.resize(event.Width, event.Height)
		return model, nil
	case chatResponse:
		model.waiting = false
		if event.err != nil {
			model.reportError(event.err)
			model.appendMessage("エラー " + event.err.Error())
			return model, tea.ClearScreen
		}
		model.appendMessage(event.text)
		return model, nil
	case tea.MouseWheelMsg:
		return model, model.scrollHistory(event)
	case tea.KeyPressMsg:
		switch event.String() {
		case "ctrl+c":
			return model, tea.Quit
		case "ctrl+d":
			if model.input.Value() == "" {
				return model, tea.Quit
			}
		case "pgup", "pgdown":
			return model, model.scrollHistory(event)
		case "enter":
			return model, model.submitPrompt()
		}
	}
	var command tea.Cmd
	model.input, command = model.input.Update(message)
	return model, command
}

// View はモデル ID、会話欄、画面下部の入力欄を描画します。
func (model *chatScreen) View() tea.View {
	var rows []string
	if model.height >= 2 {
		heading := "モデル " + ansi.Strip(model.modelID)
		if model.waiting {
			heading += "  応答待ち"
		}
		rows = append(rows, ansi.Truncate(heading, model.width, ""))
	}
	if model.height >= 4 {
		rows = append(rows, model.history.View())
	}
	if model.height >= 3 {
		rows = append(rows, strings.Repeat("─", model.width))
	}
	if model.height >= 1 {
		rows = append(rows, ansi.Truncate(model.input.View(), model.width, ""))
	}
	view := tea.NewView(strings.Join(rows, "\n"))
	view.AltScreen = true
	view.MouseMode = tea.MouseModeCellMotion
	return view
}

// resize は端末の大きさに合わせて、入力欄を最下部に配置します。
func (model *chatScreen) resize(width, height int) {
	wasAtBottom := model.history.AtBottom()
	model.width, model.height = width, height
	model.history.SetWidth(width)
	model.history.SetHeight(max(0, height-3))
	model.input.SetWidth(max(1, width-2))
	if wasAtBottom {
		model.history.GotoBottom()
	}
}

// scrollHistory は入力欄のフォーカスを保ったまま、会話欄をスクロールします。
func (model *chatScreen) scrollHistory(message tea.Msg) tea.Cmd {
	var command tea.Cmd
	model.history, command = model.history.Update(message)
	return command
}

// appendMessage は会話欄に追記し、最下部の表示中だけ新着に追従します。
func (model *chatScreen) appendMessage(text string) {
	wasAtBottom := model.history.AtBottom()
	model.messages = append(model.messages, ansi.Strip(text))
	model.history.SetContent(strings.Join(model.messages, "\n"))
	if wasAtBottom {
		model.history.GotoBottom()
	}
}

// submitPrompt は入力を解釈し、画面更新を止めずに送信します。
func (model *chatScreen) submitPrompt() tea.Cmd {
	prompt := model.input.Value()
	command := strings.TrimSpace(prompt)
	if isExitCommand(command) {
		return tea.Quit
	}
	if command == "" || model.waiting {
		return nil
	}
	model.waiting = true
	model.input.Reset()
	model.appendMessage("> " + prompt)
	ctx, sendMessage := model.ctx, model.sendMessage
	return func() tea.Msg {
		response, err := sendMessage(ctx, prompt)
		return chatResponse{text: response, err: err}
	}
}
