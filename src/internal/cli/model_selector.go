package cli

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

const modelSelectorHelp = "↑/↓ または j/k で移動  Enter で決定  Esc でキャンセル"

// modelSelector は対話画面で表示するモデル選択リストのカーソル位置と表示範囲を管理します。
type modelSelector struct {
	modelIDs       []string
	currentModelID string
	cursor         int
	offset         int
	width          int
	height         int
}

// open は表示対象のモデル一覧と現在選択中のモデルで選択状態を初期化します。
func (selector *modelSelector) open(modelIDs []string, currentModelID string, width, height int) {
	selector.modelIDs = append([]string(nil), modelIDs...)
	selector.currentModelID = currentModelID
	selector.cursor = 0
	for index, candidate := range selector.modelIDs {
		if candidate == currentModelID {
			selector.cursor = index
			break
		}
	}
	selector.offset = 0
	selector.resize(width, height)
}

// resize は端末サイズに合わせて表示範囲とスクロール位置を調整します。
func (selector *modelSelector) resize(width, height int) {
	selector.width = width
	selector.height = height
	selector.ensureCursorVisible()
}

// selectedID は現在カーソルが指しているモデル ID を返します。
func (selector *modelSelector) selectedID() string {
	if len(selector.modelIDs) == 0 || selector.cursor < 0 || selector.cursor >= len(selector.modelIDs) {
		return ""
	}
	return selector.modelIDs[selector.cursor]
}

// moveUp はカーソルを 1 つ上の項目へ移動します。
func (selector *modelSelector) moveUp() {
	if selector.cursor > 0 {
		selector.cursor--
		selector.ensureCursorVisible()
	}
}

// moveDown はカーソルを 1 つ下の項目へ移動します。
func (selector *modelSelector) moveDown() {
	if selector.cursor+1 < len(selector.modelIDs) {
		selector.cursor++
		selector.ensureCursorVisible()
	}
}

// pageUp は表示行数分だけ上へカーソルを移動します。
func (selector *modelSelector) pageUp() {
	step := max(1, selector.listHeight())
	selector.cursor = max(0, selector.cursor-step)
	selector.ensureCursorVisible()
}

// pageDown は表示行数分だけ下へカーソルを移動します。
func (selector *modelSelector) pageDown() {
	if len(selector.modelIDs) == 0 {
		return
	}
	step := max(1, selector.listHeight())
	selector.cursor = min(len(selector.modelIDs)-1, selector.cursor+step)
	selector.ensureCursorVisible()
}

// listHeight はモデル一覧に割り当てられる行数を返します。
func (selector *modelSelector) listHeight() int {
	if selector.height <= 0 {
		return 0
	}
	reserved := 0
	if selector.height >= 2 {
		reserved++ // ヘッダー
	}
	if selector.height >= 4 {
		reserved++ // 区切り線
	}
	if selector.height >= 3 {
		reserved++ // 操作ガイド
	}
	return max(1, selector.height-reserved)
}

// ensureCursorVisible はカーソルが表示範囲内に収まるようオフセットを調整します。
func (selector *modelSelector) ensureCursorVisible() {
	visibleRows := selector.listHeight()
	if visibleRows <= 0 {
		selector.offset = 0
		return
	}
	if selector.cursor < selector.offset {
		selector.offset = selector.cursor
	}
	if selector.cursor >= selector.offset+visibleRows {
		selector.offset = selector.cursor - visibleRows + 1
	}
	maxOffset := max(0, len(selector.modelIDs)-visibleRows)
	if selector.offset > maxOffset {
		selector.offset = maxOffset
	}
	if selector.offset < 0 {
		selector.offset = 0
	}
}

// render はヘッダー、モデル一覧、区切り線、操作ガイドを端末サイズに合わせて描画します。
func (selector *modelSelector) render() string {
	if selector.height <= 0 || selector.width <= 0 {
		return ""
	}

	var rows []string
	if selector.height >= 2 {
		heading := "モデルを選択（現在: " + ansi.Strip(selector.currentModelID) + "）"
		rows = append(rows, ansi.Truncate(heading, selector.width, ""))
	}

	visibleRows := selector.listHeight()
	for rowIndex := range visibleRows {
		itemIndex := selector.offset + rowIndex
		if itemIndex >= len(selector.modelIDs) {
			rows = append(rows, "")
			continue
		}
		modelID := ansi.Strip(selector.modelIDs[itemIndex])
		prefix := "  "
		if itemIndex == selector.cursor {
			prefix = "> "
		}
		suffix := ""
		if selector.modelIDs[itemIndex] == selector.currentModelID {
			suffix = "  (選択中)"
		}
		rows = append(rows, ansi.Truncate(prefix+modelID+suffix, selector.width, ""))
	}

	if selector.height >= 4 {
		rows = append(rows, strings.Repeat("─", selector.width))
	}
	if selector.height >= 3 {
		rows = append(rows, ansi.Truncate(modelSelectorHelp, selector.width, ""))
	}

	return strings.Join(rows, "\n")
}
