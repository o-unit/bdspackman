package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/o-unit/bdspackman/internal"
)

// box-drawing characters (UTF-8, single-line)
// These work across languages and terminals supporting UTF-8
var (
	horzLine   = "─" // U+2500 horizontal line
	vertLine   = "│" // U+2502 vertical line
	topLeft    = "┌" // U+250C left top corner
	topRight   = "┐" // U+2510 right top corner
	botLeft    = "└" // U+2514 left bottom corner
	botRight   = "┘" // U+2518 right bottom corner
	crossDown  = "┬" // U+252C down tee (used when line continues down)
	crossUp    = "├" // U+251C left tee (used when line comes from left)
	crossRight = "┤" // U+2524 right tee
)

// drawBox draws a box with the given content and border style.
// Returns the boxed string.
func drawBox(content string, width int) string {
	// Ensure content fits within width (with safety check)
	safeWidth := width
	if safeWidth < 4 {
		safeWidth = 4
	}
	if len(content) > safeWidth-2 {
		content = content[:safeWidth-3] + "…"
	}
	inner := content
	// Pad to fill the width
	safePadWidth := safeWidth - 2
	padding := safePadWidth - len(inner)
	if padding > 0 {
		inner += strings.Repeat(" ", padding)
	}

	return topLeft + strings.Repeat(horzLine, safeWidth-2) + topRight + "\n" +
		vertLine + " " + inner + " " + vertLine + "\n" +
		botLeft + strings.Repeat(horzLine, safeWidth-2) + botRight + "\n"
}

// drawTeeDown draws a "T" shape pointing down (line continues downward)
// Used at the bottom of a box section
func drawTeeDown(width int) string {
	// Ensure minimum width to avoid negative repeat count
	safeWidth := width
	if safeWidth < 2 {
		safeWidth = 2
	}
	return fmt.Sprintf("%s%s%s\n", crossDown, strings.Repeat(horzLine, safeWidth-2), vertLine)
}

// drawTeeUp draws a "T" shape pointing up (line comes from above)
// Used at the top of a box section
func drawTeeUp(width int) string {
	// Ensure minimum width to avoid negative repeat count
	safeWidth := width
	if safeWidth < 2 {
		safeWidth = 2
	}
	return fmt.Sprintf("%s%s%s\n", crossUp, strings.Repeat(horzLine, safeWidth-2), vertLine)
}

func writeViewContentLine(b *strings.Builder, content string, safeWidth int) {
	padding := safeWidth - 2 - lipgloss.Width(content)
	if padding < 0 {
		padding = 0
	}
	fmt.Fprintf(b, "│%s%*s\n", content, padding, "")
}

// packListLineBudget returns the number of lines available for pack rows and
// their separators. Zero means no height limit.
func (m Model) packListLineBudget() int {
	if m.ViewportHeight <= 0 {
		return 0
	}
	fixed := 17
	if m.Mode == ModeConfirmUpdate && m.PendingPlan != nil {
		fixed += len(importPlanDisplayLines(m.PendingPlan)) + 1
	}
	budget := m.ViewportHeight - fixed
	if budget < 1 {
		budget = 1
	}
	return budget
}

// packVisibleEnd returns the exclusive end index of pack rows that fit within
// budget lines starting at start.
func (m Model) packVisibleEnd(start, budget int) int {
	if start < 0 {
		start = 0
	}
	if start >= len(m.Packs) {
		return len(m.Packs)
	}

	used := 0
	end := start
	prevType := m.Packs[start].Type
	for i := start; i < len(m.Packs); i++ {
		pack := m.Packs[i]
		cost := 1
		if i > start && pack.Type != prevType {
			cost++
		}
		if i > start && used+cost > budget {
			break
		}
		used += cost
		end = i + 1
		prevType = pack.Type
		if used >= budget {
			break
		}
	}
	return end
}

// packListWindow returns the visible pack row range for the current scroll
// position and cursor.
func (m Model) packListWindow() (int, int) {
	n := len(m.Packs)
	if n == 0 {
		return 0, 0
	}
	budget := m.packListLineBudget()
	if budget <= 0 {
		return 0, n
	}

	cursor := m.Cursor
	if cursor < 0 {
		cursor = 0
	}
	if cursor >= n {
		cursor = n - 1
	}

	offset := m.PackListOffset
	if offset < 0 {
		offset = 0
	}
	if offset >= n {
		offset = n - 1
	}
	if offset > cursor {
		offset = cursor
	}

	for offset < cursor && cursor >= m.packVisibleEnd(offset, budget) {
		offset++
	}
	for offset > 0 && cursor < m.packVisibleEnd(offset-1, budget) {
		offset--
	}

	return offset, m.packVisibleEnd(offset, budget)
}

// addBrowseListHeight returns the number of file-browser rows that fit on screen.
func (m Model) addBrowseListHeight() int {
	if m.ViewportHeight <= 0 {
		return 10
	}
	height := m.ViewportHeight - 12
	if height < 1 {
		height = 1
	}
	return height
}

func truncateDisplayWidth(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= width {
		return s
	}
	if width == 1 {
		return "…"
	}
	var b strings.Builder
	current := 0
	for _, r := range s {
		w := lipgloss.Width(string(r))
		if current+w > width-1 {
			break
		}
		b.WriteRune(r)
		current += w
	}
	b.WriteString("…")
	return b.String()
}

func (m Model) renderAddBrowse(b *strings.Builder, safeWidth int) {
	height := m.addBrowseListHeight()
	lineWidth := safeWidth - 2
	if lineWidth < 0 {
		lineWidth = 0
	}

	rows := m.AddBrowseRows
	offset := m.AddBrowseOffset
	if offset < 0 {
		offset = 0
	}
	rendered := 0

	if len(rows) > 0 {
		if offset >= len(rows) {
			offset = len(rows) - 1
		}
		end := offset + height
		if end > len(rows) {
			end = len(rows)
		}
		nameWidth := lineWidth - 3
		if nameWidth < 0 {
			nameWidth = 0
		}
		for i := offset; i < end; i++ {
			row := rows[i]
			marker := " "
			if i == m.AddBrowseCursor {
				marker = selectedStyle.Render("▶")
			}
			display := truncateDisplayWidth(row.Display, nameWidth)
			writeViewContentLine(b, " "+marker+" "+display, safeWidth)
			rendered++
		}
	}

	if m.AddBrowseErr != nil && rendered < height {
		message := " Cannot open directory: " + m.AddBrowseErr.Error()
		writeViewContentLine(b, truncateDisplayWidth(message, lineWidth), safeWidth)
		rendered++
	}

	if rendered == 0 {
		writeViewContentLine(b, truncateDisplayWidth(" (No entries)", lineWidth), safeWidth)
		rendered = 1
	}

	for rendered < height {
		writeViewContentLine(b, "", safeWidth)
		rendered++
	}
}

// View renders the application.
func (m Model) View() string {

	var b strings.Builder
	width := m.ViewportWidth

	// Minimum width safety
	if width < 40 {
		width = 40
	}

	safeWidth := width
	if safeWidth < 4 {
		safeWidth = 4
	}

	// ----------------------------------------------------------------
	// [ブロック1] ヘッダー: "BDSPackMan" とバージョン情報
	// ----------------------------------------------------------------

	// 【1】ヘッダー上部の罫線を追加
	fmt.Fprintf(&b, "┌%s\n", strings.Repeat(horzLine, safeWidth-1))

	// ヘッダー行
	headerContent := "BDSPackMan " + m.Version
	if m.Commit != "" && m.Commit != "unknown" {
		headerContent += " " + m.Commit
	}
	packedContent := fmt.Sprintf(" %s ", headerContent)
	paddedContent := packedContent
	if pad := safeWidth - 2 - len(packedContent); pad > 0 {
		paddedContent += strings.Repeat(" ", pad)
	}
	fmt.Fprintf(&b, "│%s\n", paddedContent)

	// ブロック1とブロック2の区切り線 (1本線のtee)
	fmt.Fprintf(&b, "├%s\n", strings.Repeat(horzLine, safeWidth-1))

	// ----------------------------------------------------------------
	// [ブロック2] Server/World 情報と操作説明
	// ----------------------------------------------------------------

	// blank line removed: Server/World の前に不要な空白行を削除
	// Server ブロック
	// safeWidth-2 以上の長さになるように調整（マイナス repeat 回数防止）
	packedServer := fmt.Sprintf(" Server : %s ", m.Config.ServerDir)
	serverPadding := safeWidth - 2 - len(packedServer)
	if serverPadding < 0 {
		serverPadding = 0
	}
	paddedServer := packedServer + strings.Repeat(" ", serverPadding)
	fmt.Fprintf(&b, "│%s\n", paddedServer)

	packedWorld := fmt.Sprintf(" World  : %s ", m.Config.WorldName)
	worldPadding := safeWidth - 2 - len(packedWorld)
	if worldPadding < 0 {
		worldPadding = 0
	}
	paddedWorld := packedWorld + strings.Repeat(" ", worldPadding)
	fmt.Fprintf(&b, "│%s\n", paddedWorld)

	fmt.Fprintf(&b, "│%s\n", strings.Repeat(" ", safeWidth))
	// 操作説明行もsafeWidthにパディングして右罫線を揃える (8文字分余白を追加)
	// モードに応じたヘルプメッセージ（updateHelpで設定）を表示する
	helpContent := " " + m.HelpMessage + " "
	helpPadding := safeWidth - 2 - len(helpContent) + 8
	if helpPadding < 0 {
		helpPadding = 0
	}
	fmt.Fprintf(&b, "│%s%*s\n", helpContent, helpPadding, "")

	// ブロック2とブロック3の区切り線 (1本線のtee)
	fmt.Fprintf(&b, "├%s\n", strings.Repeat(horzLine, safeWidth-1))

	// ----------------------------------------------------------------
	// [ブロック3] ステータス情報枠（常に2行）
	// ----------------------------------------------------------------

	statusContent := ""
	status := m.currentStatusMessage()
	if !status.Empty() {
		statusContent = " " + RenderStatusMessage(status)
	}
	writeViewContentLine(&b, statusContent, safeWidth)

	secondLineContent := ""
	if m.Mode == ModeAddInput {
		secondLineContent = " Path: " + m.AddInput.View()
	}
	writeViewContentLine(&b, secondLineContent, safeWidth)

	// ブロックの区切り線 (1本線のtee)
	fmt.Fprintf(&b, "├%s\n", strings.Repeat(horzLine, safeWidth-1))

	// ----------------------------------------------------------------
	// [ブロック4] パック情報テーブル
	// ----------------------------------------------------------------

	if m.Mode == ModeConfirmUpdate && m.PendingPlan != nil {
		for _, line := range importPlanDisplayLines(m.PendingPlan) {
			writeViewContentLine(&b, " "+line+" ", safeWidth)
		}
		fmt.Fprintf(&b, "├%s\n", strings.Repeat(horzLine, safeWidth-1))
	}
	if m.Mode == ModeAddInput {
		m.renderAddBrowse(&b, safeWidth)
		fmt.Fprintf(&b, "└%s\n", strings.Repeat(horzLine, safeWidth))
		return b.String()
	}
	if len(m.Packs) == 0 {
		fmt.Fprintln(&b, "No packs found.")
		return b.String()
	}

	columns := m.columns()

	// 列幅の計算 (残り幅を Name 列に割り当て)
	totalFixedWidth := 0
	for _, c := range columns {
		if c.Width > 0 {
			totalFixedWidth += c.Width
		}
	}

	remainingWidth := width - totalFixedWidth - len(columns)*2 // 2は各列の間のスペース見込み
	if remainingWidth < 0 {
		remainingWidth = 0
		scale := float64(width) / float64(totalFixedWidth+len(columns)*2)
		for _, c := range columns {
			if c.Width > 0 {
				w := int(float64(c.Width) * scale)
				if w < 1 {
					w = 1
				}
				c.Width = w
			}
		}
		totalFixedWidth = 0
		for _, c := range columns {
			if c.Width > 0 {
				totalFixedWidth += c.Width
			}
		}
		remainingWidth = width - totalFixedWidth - len(columns)*2
		if remainingWidth < 0 {
			remainingWidth = 0
		}
	}
	for i, c := range columns {
		if c.Width == 0 {
			c.Width = remainingWidth
			columns[i] = c
			break
		}
	}

	// ヘッダー行: 枠内に列名を表示 (各列の間にスペースを入れる)
	headerCells := "|"
	sep := "  "
	for _, c := range columns {
		h := c.Header
		if c.Width > 0 {
			h = fmt.Sprintf("%-*s", c.Width, h)
		}
		headerCells += h + sep
	}
	// 余白調整 (safeWidth-2は枠内の実効幅、セパータ分を引く)
	effectiveWidth := safeWidth - 2 - len(headerCells)
	if effectiveWidth < 0 {
		effectiveWidth = 0
	}
	// セパレータの調整 (最後の1つ分のセパレータを戻す)
	headerCells = strings.TrimRight(headerCells, sep)
	headerLine := fmt.Sprintf("%s\n", headerCells+strings.Repeat(" ", effectiveWidth))
	fmt.Fprint(&b, headerLine)
	// ブロックの区切り線 (1本線のtee)
	fmt.Fprintf(&b, "├%s\n", strings.Repeat(horzLine, safeWidth-1))

	// パック行
	// 直前のパック種別を追跡し、種類が変わったときに罫線を入れる
	// PackTypeはiotaで0始まる int 型なので、-1で初期化して「未設定」状態にする
	start, end := m.packListWindow()
	prevPackType := -1
	if start > 0 && start < len(m.Packs) {
		prevPackType = int(m.Packs[start].Type)
	}
	regionLines := 0

	for i := start; i < end; i++ {
		pack := m.Packs[i]
		// パック種類が変わったときに罫線を入れる
		if int(pack.Type) != prevPackType && prevPackType != -1 {
			fmt.Fprintf(&b, "├%s\n", strings.Repeat(horzLine, safeWidth-1))
			regionLines++
		}
		prevPackType = int(pack.Type)

		cursor := " "
		if i == m.Cursor {
			cursor = selectedStyle.Render("▶")
		}

		// 左罫線(│)を追加
		fmt.Fprint(&b, "│")

		for col, c := range columns {
			value := c.Value(pack, i)

			if col == 0 {
				fmt.Fprintf(&b, "%s%3s ", cursor, value)
				continue
			}

			// Name 列は § カラーコードを ANSI シーケンスに変換して色を反映する
			isName := c.Header == "Name"
			if isName {
				value = convertMinecraftCodes(value)
			}

			if c.Width > 0 {
				if isName {
					// ANSI シーケンスを除外した表示幅でパディングする
					value = padAnsiRight(value, c.Width)
				} else {
					value = fmt.Sprintf("%-*s", c.Width, value)
				}
			}

			if c.Header == "Status" {
				value = RenderStatus(value, pack.Status)
			}

			fmt.Fprintf(&b, " %s ", value)
		}
		// 選択行の下は横線、それ以外は罫線なし
		if i == m.Cursor {
			// カーソル行の下は交差点なし、ただの横線
			fmt.Fprint(&b, strings.Repeat(horzLine, safeWidth)+"\n")
		} else {
			// それ以外の行は改行のみ（右ボーダー削除に対応）
			fmt.Fprint(&b, "\n")
		}
		regionLines++
		// それ以外は罫線なし（アイテム間の罫線を削除）
	}

	if budget := m.packListLineBudget(); budget > 0 {
		for regionLines < budget {
			writeViewContentLine(&b, "", safeWidth)
			regionLines++
		}
	}

	// パック一覧の下に罫線を追加 (├────────────────)
	fmt.Fprintf(&b, "├%s\n", strings.Repeat(horzLine, safeWidth))

	var (
		BPon     int
		BPoff    int
		BPdup    int
		BPsystem int
		BPerrors int
		RPon     int
		RPoff    int
		RPdup    int
		RPsystem int
		RPerrors int
	)

	for _, pack := range m.Packs {
		if pack.Type == internal.PackTypeBehavior {
			switch pack.Status {

			case internal.StatusOn:
				BPon++

			case internal.StatusOff:
				BPoff++

			case internal.StatusDuplicate:
				BPdup++

			case internal.StatusSystem:
				BPsystem++

			case internal.StatusError:
				BPerrors++
			}
		} else if pack.Type == internal.PackTypeResource {
			switch pack.Status {

			case internal.StatusOn:
				RPon++

			case internal.StatusOff:
				RPoff++

			case internal.StatusDuplicate:
				RPdup++

			case internal.StatusSystem:
				RPsystem++

			case internal.StatusError:
				RPerrors++
			}
		}
	}

	fmt.Fprintf(&b, "│ BehavierPacks  %s : %d   %s : %d   %s : %d   %s : %d   %s : %d\n",
		statusOnStyle.Render("ON"),
		BPon,
		statusOffStyle.Render("OFF"),
		BPoff,
		statusDuplicateStyle.Render("DUP"),
		BPdup,
		statusSystemStyle.Render("System"),
		BPsystem,
		statusErrorStyle.Render("Errors"),
		BPerrors,
	)

	fmt.Fprintf(&b, "│ ResourcePacks  %s : %d   %s : %d   %s : %d   %s : %d   %s : %d\n",
		statusOnStyle.Render("ON"),
		RPon,
		statusOffStyle.Render("OFF"),
		RPoff,
		statusDuplicateStyle.Render("DUP"),
		RPdup,
		statusSystemStyle.Render("System"),
		RPsystem,
		statusErrorStyle.Render("Errors"),
		RPerrors,
	)
	// ブロック4の下に底線を追加 (左罫線付き)
	fmt.Fprintf(&b, "└%s\n", strings.Repeat(horzLine, safeWidth))

	return b.String()
}
