package cli

import (
	"context"
	"fmt"
	"io"
	"math"
	"strings"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/session"
)

const chatInputHelp = "Enter で送信   Ctrl+J で改行"

// chatResponse はチャット送信の完了を画面に伝えます。
type chatResponse struct {
	text string
	err  error
}

// chatScreen は対話画面の会話履歴、入力欄、送信中の状態を保持します。
type chatScreen struct {
	ctx             context.Context
	modelID         string
	availableModels func() []string
	selectModel     func(string) error
	sendMessage     func(context.Context, string) (string, error)
	reportError     func(error)
	input           textarea.Model
	history         viewport.Model
	messages        []string
	selector        modelSelector
	selectingModel  bool
	width           int
	height          int
	contentHeight   int
	waiting         bool
}

// runChatScreen は端末を使う対話モードを実行します。
func runChatScreen(ctx context.Context, input io.Reader, output io.Writer, reportError func(error), chatSession *session.Session) error {
	chatContext, cancel := context.WithCancel(ctx)
	defer cancel()
	model := newChatScreenWithModelSelection(
		chatContext,
		chatSession.SelectedModelID(),
		chatSession.AvailableModelIDs,
		chatSession.SelectModel,
		chatSession.SendMessage,
		reportError,
	)
	warning := chatSession.InitializeWarning()
	if warning != nil {
		model.appendMessage("警告 " + warning.Error())
	}
	program := tea.NewProgram(model, tea.WithInput(input), tea.WithOutput(output), tea.WithContext(chatContext))
	_, err := program.Run()
	if err != nil {
		return fmt.Errorf("対話画面を実行できませんでした（%w）", err)
	}
	return nil
}

// newChatScreen は初期モデルで空の対話画面を準備します。
func newChatScreen(ctx context.Context, modelID string, sendMessage func(context.Context, string) (string, error), reportError func(error)) *chatScreen {
	return newChatScreenWithModelSelection(ctx, modelID, nil, nil, sendMessage, reportError)
}

// newChatScreenWithModelSelection はモデル選択機能付きの対話画面を準備します。
func newChatScreenWithModelSelection(
	ctx context.Context,
	modelID string,
	availableModels func() []string,
	selectModel func(string) error,
	sendMessage func(context.Context, string) (string, error),
	reportError func(error),
) *chatScreen {
	history := viewport.New()
	history.SoftWrap = true
	history.FillHeight = true
	history.MouseWheelEnabled = true
	input := textarea.New()
	input.Prompt = ""
	input.ShowLineNumbers = false
	input.DynamicHeight = true
	input.MaxHeight = 1
	// MaxContentHeight が 0 だと、表示上限が下書きの行数にも適用されます。
	input.MaxContentHeight = math.MaxInt
	input.MaxWidth = 0
	input.SetHeight(1)
	input.KeyMap.InsertNewline.SetKeys("ctrl+j", "shift+enter")
	return &chatScreen{
		ctx:             ctx,
		modelID:         modelID,
		availableModels: availableModels,
		selectModel:     selectModel,
		sendMessage:     sendMessage,
		reportError:     reportError,
		input:           input,
		history:         history,
	}
}

// Init は入力欄にフォーカスを合わせます。
func (model *chatScreen) Init() tea.Cmd {
	return model.input.Focus()
}

// Update は端末操作とチャットの応答を処理します。
func (model *chatScreen) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	if model.selectingModel {
		return model.updateModelSelector(message)
	}
	switch event := message.(type) {
	case tea.WindowSizeMsg:
		return model, model.resize(event)
	case chatResponse:
		model.waiting = false
		if event.err != nil {
			if model.reportError != nil {
				model.reportError(event.err)
			}
			model.appendMessage("エラー " + event.err.Error())
			return model, tea.ClearScreen
		}
		model.appendMessage(event.text)
		return model, nil
	case tea.MouseWheelMsg:
		return model, model.scrollHistory(event)
	case tea.PasteMsg:
		// textarea は CR と LF を別々に改行に変換するため、CRLF を先にまとめます。
		event.Content = strings.ReplaceAll(event.Content, "\r\n", "\n")
		message = event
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
	previousHeight := model.input.Height()
	var command tea.Cmd
	model.input, command = model.input.Update(message)
	if model.input.Height() != previousHeight {
		model.resizeHistory(model.history.AtBottom())
	}
	return model, command
}

// updateModelSelector はモデル選択 UI を表示している間の操作を処理します。
func (model *chatScreen) updateModelSelector(message tea.Msg) (tea.Model, tea.Cmd) {
	switch event := message.(type) {
	case tea.WindowSizeMsg:
		command := model.resize(event)
		model.selector.resize(model.width, model.height)
		return model, command
	case chatResponse:
		model.waiting = false
		if event.err != nil {
			if model.reportError != nil {
				model.reportError(event.err)
			}
			model.appendMessage("エラー " + event.err.Error())
			return model, tea.ClearScreen
		}
		model.appendMessage(event.text)
		return model, nil
	case tea.MouseWheelMsg:
		if event.Button == tea.MouseWheelUp {
			model.selector.moveUp()
		}
		if event.Button == tea.MouseWheelDown {
			model.selector.moveDown()
		}
		return model, nil
	case tea.KeyPressMsg:
		switch event.String() {
		case "ctrl+c":
			return model, tea.Quit
		case "esc":
			model.selectingModel = false
			return model, nil
		case "up", "k":
			model.selector.moveUp()
			return model, nil
		case "down", "j":
			model.selector.moveDown()
			return model, nil
		case "pgup":
			model.selector.pageUp()
			return model, nil
		case "pgdown":
			model.selector.pageDown()
			return model, nil
		case "enter":
			return model, model.confirmModelSelection()
		}
	}
	return model, nil
}

// View はモデル ID、会話欄、画面下部の入力欄を描画します。
func (model *chatScreen) View() tea.View {
	if model.selectingModel {
		view := tea.NewView(model.selector.render())
		view.AltScreen = true
		view.MouseMode = tea.MouseModeCellMotion
		return view
	}
	var rows []string
	if model.height >= 2 {
		heading := "モデル " + ansi.Strip(model.modelID)
		if model.waiting {
			heading += "  応答待ち"
		}
		rows = append(rows, ansi.Truncate(heading, model.width, ""))
	}
	if model.history.Height() > 0 {
		rows = append(rows, model.history.View())
		rows = append(rows, strings.Repeat("─", model.width))
	}
	if model.height >= 1 && model.width >= 1 {
		rows = append(rows, model.input.View())
	}
	if model.showInputHelp() {
		rows = append(rows, chatInputHelp)
	}
	view := tea.NewView(strings.Join(rows, "\n"))
	view.AltScreen = true
	view.MouseMode = tea.MouseModeCellMotion
	return view
}

// showInputHelp は操作案内を収める幅と高さがあるかを判定します。
func (model *chatScreen) showInputHelp() bool {
	return model.height >= 5 && model.width >= ansi.StringWidth(chatInputHelp)
}

// chatInputPrompt は先頭行の入力記号と、折り返し行や改行後の字下げを返します。
func chatInputPrompt(info textarea.PromptInfo) string {
	if info.LineNumber == 0 {
		return "> "
	}
	return "  "
}

// resize は端末の大きさに合わせて、入力欄を最下部に配置します。
func (model *chatScreen) resize(event tea.WindowSizeMsg) tea.Cmd {
	wasAtBottom := model.history.AtBottom()
	model.width, model.height = event.Width, event.Height
	model.contentHeight = model.height
	if model.height >= 2 {
		model.contentHeight-- // モデル名
	}
	if model.height >= 4 {
		model.contentHeight-- // 会話欄と入力欄の区切り線
	}
	if model.showInputHelp() {
		model.contentHeight-- // 操作案内
	}
	model.input.MaxHeight = max(1, model.contentHeight-1) // 会話欄の 1 行を確保する。
	if model.height < 4 {
		model.input.MaxHeight = max(1, model.contentHeight)
	}
	if model.width >= 4 {
		model.input.SetPromptFunc(2, chatInputPrompt)
	} else {
		model.input.SetPromptFunc(0, nil)
	}
	model.input.SetWidth(model.width)
	var command tea.Cmd
	model.input, command = model.input.Update(event)
	model.history.SetWidth(max(1, model.width))
	model.resizeHistory(wasAtBottom)
	return command
}

// resizeHistory は残りの高さを会話欄に割り当て、スクロール位置を調整します。
func (model *chatScreen) resizeHistory(wasAtBottom bool) {
	historyHeight := 0
	if model.height >= 4 {
		historyHeight = model.contentHeight - model.input.Height()
	}
	model.history.SetHeight(historyHeight)
	if wasAtBottom || model.history.PastBottom() {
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
	if isModelCommand(command) {
		model.input.Reset()
		model.resizeHistory(model.history.AtBottom())
		model.openModelSelector()
		return nil
	}
	model.waiting = true
	model.appendMessage("> " + strings.ReplaceAll(prompt, "\n", "\n  "))
	model.input.Reset()
	model.resizeHistory(model.history.AtBottom())
	ctx, sendMessage := model.ctx, model.sendMessage
	return func() tea.Msg {
		response, err := sendMessage(ctx, prompt)
		return chatResponse{text: response, err: err}
	}
}

// openModelSelector は起動時に取得済みのモデル一覧で選択 UI を開きます。
func (model *chatScreen) openModelSelector() {
	if model.availableModels == nil {
		return
	}
	modelIDs := model.availableModels()
	if len(modelIDs) == 0 {
		model.appendMessage("エラー 選択できるモデルがありません")
		return
	}
	model.selector.open(modelIDs, model.modelID, model.width, model.height)
	model.selectingModel = true
}

// confirmModelSelection は選択中のモデルを確定して対話画面に戻ります。
func (model *chatScreen) confirmModelSelection() tea.Cmd {
	chosenModelID := model.selector.selectedID()
	model.selectingModel = false
	if chosenModelID == "" || chosenModelID == model.modelID {
		return nil
	}
	if model.selectModel == nil {
		model.modelID = chosenModelID
		model.appendMessage("モデルを " + chosenModelID + " に切り替えました")
		return nil
	}
	err := model.selectModel(chosenModelID)
	model.modelID = chosenModelID
	model.appendMessage("モデルを " + chosenModelID + " に切り替えました")
	if err != nil {
		if model.reportError != nil {
			model.reportError(err)
		}
		model.appendMessage("エラー " + err.Error())
		return tea.ClearScreen
	}
	return nil
}
