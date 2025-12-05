package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// ==================== 配置结构 ====================
type Config struct {
	Rows       int
	Cols       int
	Frame      int
	UseANSI    bool
	Platform   string
	TreeHeight int
	TreeWidth  int
	CenterCol  int
}

// ANSI颜色代码
type ANSICodes struct {
	Reset       string
	Red         string
	Green       string
	Yellow      string
	Blue        string
	Magenta     string
	Cyan        string
	White       string
	BrightRed   string
	BrightGreen string
	Background  string
	Clear       string
	Home        string
	HideCursor  string
	ShowCursor  string
}

// ==================== 平台检测 ====================
func detectPlatform() (string, bool) {
	platform := runtime.GOOS

	// 检查ANSI支持
	useANSI := false

	if platform == "windows" {
		// Windows: 检查是否支持ANSI
		term := os.Getenv("TERM")
		ansicon := os.Getenv("ANSICON")
		wtSession := os.Getenv("WT_SESSION")

		// 如果设置了这些环境变量，通常支持ANSI
		if term != "" || strings.Contains(ansicon, "ON") || wtSession != "" {
			useANSI = true
		}
		// Windows Terminal 或现代终端通常支持ANSI
	} else {
		// Unix/Linux/macOS 通常支持ANSI
		useANSI = true
	}

	return platform, useANSI
}

func getANSICodes(useANSI bool) ANSICodes {
	if !useANSI {
		return ANSICodes{} // 返回空的ANSI代码
	}

	return ANSICodes{
		Reset:       "\033[0m",
		Red:         "\033[31m",
		Green:       "\033[32m",
		Yellow:      "\033[33m",
		Blue:        "\033[34m",
		Magenta:     "\033[35m",
		Cyan:        "\033[36m",
		White:       "\033[37m",
		BrightRed:   "\033[91m",
		BrightGreen: "\033[92m",
		Background:  "\033[48;5;234m",
		Clear:       "\033[2J",
		Home:        "\033[H",
		HideCursor:  "\033[?25l",
		ShowCursor:  "\033[?25h",
	}
}

// ==================== 终端尺寸检测 ====================
func getTerminalSize() (int, int) {
	var rows, cols int

	if runtime.GOOS == "windows" {
		// Windows 方法
		cmd := exec.Command("cmd", "/c", "mode", "con")
		output, err := cmd.Output()
		if err == nil {
			str := string(output)
			lines := strings.Split(str, "\n")

			for _, line := range lines {
				line = strings.ToLower(strings.TrimSpace(line))
				if strings.Contains(line, "行") || strings.Contains(line, "lines") {
					if idx := strings.Index(line, ":"); idx != -1 {
						linesStr := strings.TrimSpace(line[idx+1:])
						if val, err := strconv.Atoi(linesStr); err == nil {
							rows = val
						}
					}
				}
				if strings.Contains(line, "列") || strings.Contains(line, "columns") {
					if idx := strings.Index(line, ":"); idx != -1 {
						colsStr := strings.TrimSpace(line[idx+1:])
						if val, err := strconv.Atoi(colsStr); err == nil {
							cols = val
						}
					}
				}
			}
		}

		if rows == 0 || cols == 0 {
			// 使用环境变量作为备选
			rowsStr := os.Getenv("LINES")
			colsStr := os.Getenv("COLUMNS")

			if r, err := strconv.Atoi(rowsStr); err == nil {
				rows = r
			}
			if c, err := strconv.Atoi(colsStr); err == nil {
				cols = c
			}
		}
	} else {
		// Unix/Linux/macOS 方法
		cmd := exec.Command("stty", "size")
		cmd.Stdin = os.Stdin
		out, err := cmd.Output()

		if err == nil {
			parts := strings.Fields(string(out))
			if len(parts) >= 2 {
				rows, _ = strconv.Atoi(parts[0])
				cols, _ = strconv.Atoi(parts[1])
			}
		}

		if rows == 0 || cols == 0 {
			// 使用环境变量作为备选
			rowsStr := os.Getenv("LINES")
			colsStr := os.Getenv("COLUMNS")

			if r, err := strconv.Atoi(rowsStr); err == nil {
				rows = r
			}
			if c, err := strconv.Atoi(colsStr); err == nil {
				cols = c
			}
		}
	}

	// 设置默认值
	if rows < 10 || cols < 20 {
		rows = 25
		cols = 80
	}

	return rows, cols
}

// ==================== 屏幕控制 ====================
func clearScreen(ansi ANSICodes) {
	if ansi.Clear != "" {
		fmt.Print(ansi.Clear + ansi.Home)
	} else {
		// 非ANSI方式清屏
		if runtime.GOOS == "windows" {
			cmd := exec.Command("cmd", "/c", "cls")
			cmd.Stdout = os.Stdout
			cmd.Run()
		} else {
			cmd := exec.Command("clear")
			cmd.Stdout = os.Stdout
			cmd.Run()
		}
	}
}

func setCursorPosition(row, col int, ansi ANSICodes) {
	if ansi.Home != "" && row > 0 && col > 0 {
		fmt.Printf("\033[%d;%dH", row, col)
	}
}

// ==================== 圣诞树渲染核心 ====================
// 智能渲染器：根据平台选择渲染方式
type ChristmasTreeRenderer struct {
	config   Config
	ansi     ANSICodes
	lastRows int
	lastCols int
}

func NewRenderer() *ChristmasTreeRenderer {
	platform, useANSI := detectPlatform()
	rows, cols := getTerminalSize()

	config := Config{
		Rows:       rows,
		Cols:       cols,
		Frame:      0,
		UseANSI:    useANSI,
		Platform:   platform,
		TreeHeight: rows - 8,
		TreeWidth:  cols - 10,
		CenterCol:  cols / 2,
	}

	if config.TreeHeight < 15 {
		config.TreeHeight = 15
	}
	if config.TreeHeight > 40 {
		config.TreeHeight = 40
	}
	if config.TreeWidth < 30 {
		config.TreeWidth = 30
	}
	if config.TreeWidth > 100 {
		config.TreeWidth = 100
	}

	ansi := getANSICodes(useANSI)

	return &ChristmasTreeRenderer{
		config:   config,
		ansi:     ansi,
		lastRows: rows,
		lastCols: cols,
	}
}

func (r *ChristmasTreeRenderer) UpdateConfig() {
	rows, cols := getTerminalSize()

	// 如果尺寸变化超过10%，重新计算
	if abs(rows-r.lastRows) > r.lastRows/10 || abs(cols-r.lastCols) > r.lastCols/10 {
		r.config.Rows = rows
		r.config.Cols = cols
		r.config.TreeHeight = rows - 8
		r.config.TreeWidth = cols - 10
		r.config.CenterCol = cols / 2

		if r.config.TreeHeight < 15 {
			r.config.TreeHeight = 15
		}
		if r.config.TreeHeight > 40 {
			r.config.TreeHeight = 40
		}
		if r.config.TreeWidth < 30 {
			r.config.TreeWidth = 30
		}
		if r.config.TreeWidth > 100 {
			r.config.TreeWidth = 100
		}

		r.lastRows = rows
		r.lastCols = cols
	}

	r.config.Frame++
}

func (r *ChristmasTreeRenderer) Render() {
	// 清屏
	clearScreen(r.ansi)

	if r.config.UseANSI {
		r.renderWithANSI()
	} else {
		r.renderWithoutANSI()
	}
}

// 带ANSI的渲染（美观版）
func (r *ChristmasTreeRenderer) renderWithANSI() {
	// 隐藏光标
	if r.ansi.HideCursor != "" {
		fmt.Print(r.ansi.HideCursor)
	}

	// 打印雪花背景
	r.renderSnow()

	// 计算树层
	layers := r.calculateLayers()

	// 当前行
	currentRow := 3

	// 树顶星星
	starSymbols := []string{"★", "☆", "✰", "*"}
	starSymbol := starSymbols[r.config.Frame/20%len(starSymbols)]
	starColor := r.ansi.Yellow
	if r.config.Frame%10 < 5 {
		starColor = r.ansi.BrightRed
	}

	setCursorPosition(currentRow, r.config.CenterCol, r.ansi)
	fmt.Print(starColor + starSymbol + r.ansi.Reset)
	currentRow++

	// 绘制每层树冠
	for layerIdx, layerHeight := range layers {
		for rowInLayer := 0; rowInLayer < layerHeight; rowInLayer++ {
			width := r.calculateWidth(layerIdx, rowInLayer, layerHeight)
			leftCol := r.config.CenterCol - width/2

			setCursorPosition(currentRow, leftCol, r.ansi)

			// 绘制该行
			for col := 0; col < width; col++ {
				char, color := r.getTreeCharANSI(layerIdx, rowInLayer, col, width)
				fmt.Print(color + char + r.ansi.Reset)
			}

			currentRow++
		}

		// 层间装饰
		if layerIdx < len(layers)-1 {
			r.renderLayerDecoration(currentRow, layerIdx)
			currentRow++
		}
	}

	// 绘制树干
	r.renderTrunk(currentRow)
	currentRow += 3

	// 树下礼物
	if r.config.TreeWidth > 30 {
		r.renderGifts(currentRow)
		currentRow++
	}

	// 祝福语
	r.renderGreeting()

	// 信息栏
	r.renderInfo()
}

// 不带ANSI的渲染（兼容版）
func (r *ChristmasTreeRenderer) renderWithoutANSI() {
	// 使用字符构建整个屏幕
	screen := make([]string, r.config.Rows)

	// 初始化屏幕
	for i := range screen {
		screen[i] = strings.Repeat(" ", r.config.Cols)
	}

	// 添加雪花
	screen = r.addSnowToScreen(screen)

	// 计算树层
	layers := r.calculateLayers()

	// 当前行
	currentRow := 3

	// 树顶星星
	starSymbols := []string{"*", "+", ".", "@"}
	starSymbol := starSymbols[r.config.Frame/20%len(starSymbols)]
	screen[currentRow] = r.replaceAt(screen[currentRow], r.config.CenterCol, starSymbol)
	currentRow++

	// 绘制每层树冠
	for layerIdx, layerHeight := range layers {
		for rowInLayer := 0; rowInLayer < layerHeight; rowInLayer++ {
			width := r.calculateWidth(layerIdx, rowInLayer, layerHeight)
			leftCol := r.config.CenterCol - width/2

			// 构建该行
			line := ""
			for col := 0; col < width; col++ {
				line += r.getTreeCharBasic(layerIdx, rowInLayer, col, width)
			}

			screen[currentRow] = r.replaceAt(screen[currentRow], leftCol, line)
			currentRow++
		}

		// 层间装饰
		if layerIdx < len(layers)-1 {
			decorWidth := r.config.TreeWidth/2 + 5
			if decorWidth > 20 {
				decorWidth = 20
			}

			leftCol := r.config.CenterCol - decorWidth/2
			decorLine := ""
			for i := 0; i < decorWidth; i++ {
				if (i+r.config.Frame)%4 == 0 {
					decorLine += "="
				} else {
					decorLine += "-"
				}
			}

			screen[currentRow] = r.replaceAt(screen[currentRow], leftCol, decorLine)
			currentRow++
		}
	}

	// 绘制树干
	trunkHeight := 3
	if r.config.TreeHeight > 25 {
		trunkHeight = 4
	}

	trunkWidth := 5
	if r.config.TreeWidth > 60 {
		trunkWidth = 7
	}

	trunkLeft := r.config.CenterCol - trunkWidth/2

	for i := 0; i < trunkHeight; i++ {
		trunkLine := ""
		trunkChars := []string{"#", "H", "M", "W", "N"}
		trunkChar := trunkChars[(r.config.Frame/3+i)%len(trunkChars)]

		for j := 0; j < trunkWidth; j++ {
			trunkLine += trunkChar
		}

		screen[currentRow] = r.replaceAt(screen[currentRow], trunkLeft, trunkLine)
		currentRow++
	}

	// 树下礼物
	if r.config.TreeWidth > 30 {
		giftCount := 3
		if r.config.TreeWidth > 50 {
			giftCount = 5
		}

		giftSpacing := r.config.TreeWidth / (giftCount + 1)
		giftSymbols := []string{"[G]", "[P]", "[B]", "[X]", "[O]"}

		giftStartCol := (r.config.Cols - r.config.TreeWidth) / 2
		for i := 0; i < giftCount; i++ {
			giftCol := giftStartCol + (i+1)*giftSpacing
			giftSymbol := giftSymbols[(r.config.Frame/20+i)%len(giftSymbols)]
			screen[currentRow] = r.replaceAt(screen[currentRow], giftCol, giftSymbol)
		}
		currentRow++
	}

	// 祝福语
	screen = r.addGreetingToScreen(screen)

	// 信息栏
	screen = r.addInfoToScreen(screen)

	// 打印整个屏幕
	for _, line := range screen {
		fmt.Println(line)
	}
}

// ==================== 辅助渲染函数 ====================
func (r *ChristmasTreeRenderer) calculateLayers() []int {
	// 根据树高计算层数
	layers := []int{4, 6, 8, 10}

	if r.config.TreeHeight < 20 {
		layers = []int{3, 5, 7}
	} else if r.config.TreeHeight > 30 {
		layers = []int{5, 7, 9, 11, 13}
	}

	return layers
}

func (r *ChristmasTreeRenderer) calculateWidth(layerIdx, rowInLayer, layerHeight int) int {
	// 计算当前行宽度
	widthFactor := 0.3 + float64(layerIdx)*0.7/float64(len(r.calculateLayers()))
	rowProgress := float64(rowInLayer+1) / float64(layerHeight)
	width := int(float64(r.config.TreeWidth) * widthFactor * rowProgress)

	if width < 3 {
		width = 3
	}
	return width
}

// ANSI版本：获取树字符（带颜色）
func (r *ChristmasTreeRenderer) getTreeCharANSI(layerIdx, row, col, width int) (string, string) {
	// 基本颜色
	baseColors := []string{r.ansi.Green, r.ansi.BrightGreen, r.ansi.Cyan, r.ansi.Blue}
	baseColor := baseColors[layerIdx%len(baseColors)]

	// 基本字符
	leafChars := []string{"*", "+", ".", "\""}
	leafChar := leafChars[(layerIdx+row+col)%len(leafChars)]

	// 装饰品概率
	decorationProb := 8

	// 边缘更容易有装饰
	if col == 0 || col == width-1 {
		decorationProb = 20
	} else if row%2 == 0 && col%3 == 0 {
		decorationProb = 12
	}

	// 决定是否放装饰品
	if rand.Intn(100) < decorationProb && r.config.Frame%15 < 10 {
		decorationChars := []string{"●", "○", "◎", "♦"}
		decorationColors := []string{r.ansi.Red, r.ansi.Blue, r.ansi.Yellow, r.ansi.Magenta}

		charIdx := (r.config.Frame/10 + layerIdx + row + col) % len(decorationChars)
		colorIdx := (r.config.Frame/15 + layerIdx + row) % len(decorationColors)

		return decorationChars[charIdx], decorationColors[colorIdx]
	}

	return leafChar, baseColor
}

// 基本版本：获取树字符（无颜色）
func (r *ChristmasTreeRenderer) getTreeCharBasic(layerIdx, row, col, width int) string {
	leafChars := []string{"*", "+", ".", "\"", "'"}
	decorChars := []string{"@", "O", "0", "&", "%"}

	// 边缘更容易有装饰
	isEdge := col == 0 || col == width-1
	isSpecial := (row+col+r.config.Frame)%7 == 0

	if isEdge && r.config.Frame%20 < 10 {
		return decorChars[(r.config.Frame/10+layerIdx+row+col)%len(decorChars)]
	} else if isSpecial && r.config.Frame%15 < 10 {
		return decorChars[(r.config.Frame/5+layerIdx+row)%len(decorChars)]
	}

	return leafChars[(layerIdx+row+col)%len(leafChars)]
}

// 渲染雪花（ANSI版本）
func (r *ChristmasTreeRenderer) renderSnow() {
	if r.ansi.Home == "" {
		return
	}

	snowflakes := []string{"❄", "❅", "*", ".", "+"}
	snowCount := r.config.Rows * r.config.Cols / 150
	if snowCount > 30 {
		snowCount = 30
	}

	for i := 0; i < snowCount; i++ {
		x := (r.config.Frame*2 + i*13) % r.config.Cols
		y := (r.config.Frame + i*7) % r.config.Rows

		if x > 0 && x < r.config.Cols && y > 0 && y < r.config.Rows {
			snow := snowflakes[(r.config.Frame+i)%len(snowflakes)]
			if rand.Intn(100) < 40 {
				color := fmt.Sprintf("\033[9%dm", rand.Intn(2)+7)
				setCursorPosition(y, x, r.ansi)
				fmt.Print(color + snow + r.ansi.Reset)
			}
		}
	}
}

// 添加雪花到屏幕（基本版本）
func (r *ChristmasTreeRenderer) addSnowToScreen(screen []string) []string {
	snowChars := []string{".", "*", "+", "'"}
	snowCount := r.config.Cols / 8
	if snowCount > 20 {
		snowCount = 20
	}

	for i := 0; i < snowCount; i++ {
		col := (r.config.Frame*3 + i*17) % r.config.Cols
		row := (r.config.Frame + i*13) % len(screen)

		if row >= 0 && row < len(screen) && col >= 0 && col < r.config.Cols {
			ch := string(screen[row][col])
			if ch == " " {
				snowChar := snowChars[(r.config.Frame+i)%len(snowChars)]
				screen[row] = r.replaceAt(screen[row], col, snowChar)
			}
		}
	}

	return screen
}

// 渲染层间装饰
func (r *ChristmasTreeRenderer) renderLayerDecoration(row, layerIdx int) {
	decorWidth := r.config.TreeWidth / 3
	if decorWidth < 10 {
		decorWidth = 10
	}

	leftCol := r.config.CenterCol - decorWidth/2
	setCursorPosition(row, leftCol, r.ansi)

	decorChars := []string{"-", "=", "~", "_"}
	decorChar := decorChars[layerIdx%len(decorChars)]
	decorColors := []string{r.ansi.Red, r.ansi.Yellow, r.ansi.Magenta, r.ansi.Cyan}
	decorColor := decorColors[layerIdx%len(decorColors)]

	for i := 0; i < decorWidth; i++ {
		if (i+r.config.Frame)%4 == 0 {
			fmt.Print(decorColor + decorChar + r.ansi.Reset)
		} else {
			fmt.Print(" ")
		}
	}
}

// 渲染树干
func (r *ChristmasTreeRenderer) renderTrunk(startRow int) {
	trunkHeight := 3
	if r.config.TreeHeight > 25 {
		trunkHeight = 4
	}

	trunkWidth := 5
	if r.config.TreeWidth > 60 {
		trunkWidth = 7
	}

	trunkLeft := r.config.CenterCol - trunkWidth/2

	for i := 0; i < trunkHeight; i++ {
		setCursorPosition(startRow+i, trunkLeft, r.ansi)

		trunkLine := ""
		trunkChars := []string{"█", "▓", "▒", "░"}
		trunkColor := r.getTrunkColor(i)

		for j := 0; j < trunkWidth; j++ {
			char := trunkChars[(r.config.Frame/3+i+j)%len(trunkChars)]
			trunkLine += trunkColor + char + r.ansi.Reset
		}

		fmt.Print(trunkLine)
	}
}

func (r *ChristmasTreeRenderer) getTrunkColor(row int) string {
	colors := []string{r.ansi.Yellow, r.ansi.Red, r.ansi.Blue, r.ansi.Magenta}
	return colors[(r.config.Frame/5+row)%len(colors)]
}

// 渲染礼物
func (r *ChristmasTreeRenderer) renderGifts(row int) {
	giftSymbols := []string{"🎁", "🎀", "🎊", "🎉", "📦"}
	if !r.config.UseANSI {
		giftSymbols = []string{"[G]", "[P]", "[B]", "[X]", "[O]"}
	}

	giftCount := r.config.TreeWidth / 20
	if giftCount > 5 {
		giftCount = 5
	}
	if giftCount < 2 {
		giftCount = 2
	}

	giftSpacing := r.config.TreeWidth / (giftCount + 1)
	giftStartCol := (r.config.Cols - r.config.TreeWidth) / 2

	for i := 0; i < giftCount; i++ {
		giftCol := giftStartCol + (i+1)*giftSpacing

		if r.config.UseANSI {
			giftColors := []string{r.ansi.Red, r.ansi.Blue, r.ansi.Yellow, r.ansi.Magenta, r.ansi.Cyan}
			giftColor := giftColors[i%len(giftColors)]
			giftSymbol := giftSymbols[(r.config.Frame/20+i)%len(giftSymbols)]

			setCursorPosition(row, giftCol, r.ansi)
			fmt.Print(giftColor + giftSymbol + r.ansi.Reset)
		} else {
			giftSymbol := giftSymbols[(r.config.Frame/20+i)%len(giftSymbols)]
			setCursorPosition(row, giftCol, r.ansi)
			fmt.Print(giftSymbol)
		}
	}
}

// 渲染祝福语
func (r *ChristmasTreeRenderer) renderGreeting() {
	greetings := []string{
		"圣诞快乐！",
		"Merry Christmas!",
		"节日愉快！",
		"新年快乐！",
	}

	greeting := greetings[r.config.Frame/50%len(greetings)]
	greetingRow := r.config.Rows - 6
	if greetingRow < 10 {
		greetingRow = r.config.Rows - 3
	}

	greetingCol := r.config.Cols/2 - len(greeting)/2
	if greetingCol < 2 {
		greetingCol = 2
	}

	if r.config.UseANSI && r.config.Frame%30 < 20 {
		greetingColors := []string{r.ansi.Red, r.ansi.Yellow, r.ansi.Cyan, r.ansi.Magenta}
		greetingColor := greetingColors[r.config.Frame/10%len(greetingColors)]

		// 带边框
		border := strings.Repeat("=", len(greeting)+4)
		setCursorPosition(greetingRow-1, greetingCol-2, r.ansi)
		fmt.Print(r.ansi.Blue + border + r.ansi.Reset)

		setCursorPosition(greetingRow, greetingCol-2, r.ansi)
		fmt.Print(r.ansi.Blue + "| " + greetingColor + greeting + r.ansi.Blue + " |" + r.ansi.Reset)

		setCursorPosition(greetingRow+1, greetingCol-2, r.ansi)
		fmt.Print(r.ansi.Blue + border + r.ansi.Reset)
	} else {
		setCursorPosition(greetingRow, greetingCol, r.ansi)
		if r.config.UseANSI {
			fmt.Print(r.ansi.Yellow + greeting + r.ansi.Reset)
		} else {
			fmt.Print(greeting)
		}
	}
}

// 添加祝福语到屏幕（基本版本）
func (r *ChristmasTreeRenderer) addGreetingToScreen(screen []string) []string {
	greetings := []string{
		"圣诞快乐！",
		"Merry Christmas!",
		"节日愉快！",
		"新年快乐！",
	}

	greeting := greetings[r.config.Frame/50%len(greetings)]

	row := len(screen) - 6
	if row < 10 {
		row = len(screen) - 3
	}

	col := (r.config.Cols - len(greeting)) / 2
	if col < 2 {
		col = 2
	}

	// 添加边框
	border := strings.Repeat("=", len(greeting)+4)
	screen[row-1] = r.replaceAt(screen[row-1], col-2, border)
	screen[row] = r.replaceAt(screen[row], col-2, "| "+greeting+" |")
	screen[row+1] = r.replaceAt(screen[row+1], col-2, border)

	return screen
}

// 渲染信息栏
func (r *ChristmasTreeRenderer) renderInfo() {
	infoRow := r.config.Rows - 2
	if infoRow < 5 {
		infoRow = r.config.Rows - 1
	}

	mode := "ANSI彩色模式"
	if !r.config.UseANSI {
		mode = "兼容字符模式"
	}

	info := fmt.Sprintf("平台: %s | 模式: %s | 终端: %dx%d | 帧: %d",
		r.config.Platform, mode, r.config.Cols, r.config.Rows, r.config.Frame)

	setCursorPosition(infoRow, 2, r.ansi)
	if r.config.UseANSI {
		fmt.Print(r.ansi.White + info + r.ansi.Reset)
	} else {
		fmt.Print(info)
	}

	exitMsg := "按 Ctrl+C 退出"
	setCursorPosition(infoRow+1, 2, r.ansi)
	if r.config.UseANSI {
		fmt.Print(r.ansi.BrightGreen + exitMsg + r.ansi.Reset)
	} else {
		fmt.Print(exitMsg)
	}
}

// 添加信息到屏幕（基本版本）
func (r *ChristmasTreeRenderer) addInfoToScreen(screen []string) []string {
	mode := "兼容字符模式"
	if r.config.UseANSI {
		mode = "ANSI彩色模式"
	}

	info := fmt.Sprintf("平台: %s | 模式: %s | 终端: %dx%d | 帧: %d",
		r.config.Platform, mode, r.config.Cols, r.config.Rows, r.config.Frame)
	exitMsg := "按 Ctrl+C 退出"

	screen[len(screen)-2] = r.replaceAt(screen[len(screen)-2], 2, info)
	screen[len(screen)-1] = r.replaceAt(screen[len(screen)-1], 2, exitMsg)

	return screen
}

// ==================== 工具函数 ====================
func (r *ChristmasTreeRenderer) replaceAt(str string, index int, replacement string) string {
	if index < 0 || index >= len(str) {
		return str
	}

	end := index + len(replacement)
	if end > len(str) {
		end = len(str)
		replacement = replacement[:end-index]
	}

	return str[:index] + replacement + str[end:]
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// ==================== 主函数 ====================
func main() {
	// 初始化随机种子
	rand.Seed(time.Now().UnixNano())

	// 显示启动信息
	fmt.Println("🎄 智能圣诞树 v2.0 🎄")
	fmt.Println("正在检测系统平台和终端能力...")

	// 检测平台
	platform, useANSI := detectPlatform()
	mode := "ANSI彩色模式"
	if !useANSI {
		mode = "兼容字符模式"
	}

	fmt.Printf("检测到: %s 平台 | 使用: %s\n", platform, mode)
	fmt.Println("正在启动动画...")
	time.Sleep(2 * time.Second)

	// 设置退出信号处理
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)

	go func() {
		<-c
		// 恢复光标
		ansi := getANSICodes(useANSI)
		if ansi.ShowCursor != "" {
			fmt.Print(ansi.ShowCursor)
		}

		clearScreen(ansi)
		fmt.Println("\n🎄 感谢观看！圣诞快乐！ 🎄\n")
		fmt.Printf("运行统计:\n")
		fmt.Printf("- 平台: %s\n", platform)
		fmt.Printf("- 模式: %s\n", mode)
		fmt.Println("\n再见！")
		os.Exit(0)
	}()

	// 创建渲染器
	renderer := NewRenderer()

	// 运行动画主循环
	for {
		// 更新配置
		renderer.UpdateConfig()

		// 渲染圣诞树
		renderer.Render()

		// 控制帧率
		time.Sleep(120 * time.Millisecond)
	}
}
