package main

import (
	"fmt"
	"image/color"
	"log"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	GridWidth  = 10 // 网格宽度
	GridHeight = 10 // 网格高度
	MineCount  = 15 // 地雷数量
	CellSize   = 40 // 单元格大小（像素）
)

// Cell 表示一个单元格
type Cell struct {
	IsMine    bool // 是否是地雷
	IsOpen    bool // 是否已揭开
	IsFlagged bool // 是否标记为旗帜
	Adjacent  int  // 相邻地雷数量
}

// Game 结构体存储游戏状态
type Game struct {
	Grid        [GridHeight][GridWidth]Cell
	GameOver    bool
	Won         bool
	MouseDown   bool
	Initialized bool
}

// NewGame 创建新游戏
func NewGame() *Game {
	rand.Seed(time.Now().UnixNano())
	g := &Game{}
	g.Init()
	return g
}

// Init 初始化游戏
func (g *Game) Init() {
	g.GameOver = false
	g.Won = false
	g.Initialized = true

	// 清空网格
	for y := 0; y < GridHeight; y++ {
		for x := 0; x < GridWidth; x++ {
			g.Grid[y][x] = Cell{}
		}
	}

	// 随机放置地雷
	minesPlaced := 0
	for minesPlaced < MineCount {
		x := rand.Intn(GridWidth)
		y := rand.Intn(GridHeight)
		if !g.Grid[y][x].IsMine {
			g.Grid[y][x].IsMine = true
			minesPlaced++
		}
	}

	// 计算每个格子周围的地雷数
	for y := 0; y < GridHeight; y++ {
		for x := 0; x < GridWidth; x++ {
			if !g.Grid[y][x].IsMine {
				g.Grid[y][x].Adjacent = g.countAdjacentMines(x, y)
			}
		}
	}
}

// countAdjacentMines 计算相邻地雷数
func (g *Game) countAdjacentMines(x, y int) int {
	count := 0
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			nx, ny := x+dx, y+dy
			if nx >= 0 && nx < GridWidth && ny >= 0 && ny < GridHeight {
				if g.Grid[ny][nx].IsMine {
					count++
				}
			}
		}
	}
	return count
}

// openCell 揭开单元格
func (g *Game) openCell(x, y int) {
	if x < 0 || x >= GridWidth || y < 0 || y >= GridHeight {
		return
	}
	cell := &g.Grid[y][x]
	if cell.IsOpen || cell.IsFlagged {
		return
	}

	cell.IsOpen = true

	if cell.IsMine {
		g.GameOver = true
		g.revealAllMines()
		return
	}

	// 如果周围没有地雷，递归揭开相邻格子
	if cell.Adjacent == 0 {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				g.openCell(x+dx, y+dy)
			}
		}
	}

	// 检查是否胜利
	g.checkWin()
}

// revealAllMines 揭示所有地雷
func (g *Game) revealAllMines() {
	for y := 0; y < GridHeight; y++ {
		for x := 0; x < GridWidth; x++ {
			if g.Grid[y][x].IsMine {
				g.Grid[y][x].IsOpen = true
			}
		}
	}
}

// checkWin 检查是否胜利
func (g *Game) checkWin() {
	for y := 0; y < GridHeight; y++ {
		for x := 0; x < GridWidth; x++ {
			cell := &g.Grid[y][x]
			if !cell.IsMine && !cell.IsOpen {
				return // 还有非地雷格子未揭开
			}
		}
	}
	g.Won = true
	g.GameOver = true
}

// Update 处理输入和更新数据
func (g *Game) Update() error {
	if g.GameOver {
		// 按 R 重新开始
		if inpututil.IsKeyJustPressed(ebiten.KeyR) {
			g.Init()
		}
		return nil
	}

	// 获取鼠标位置
	mx, my := ebiten.CursorPosition()
	cellX := mx / CellSize
	cellY := my / CellSize

	// 左键点击揭开格子
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if cellX >= 0 && cellX < GridWidth && cellY >= 0 && cellY < GridHeight {
			g.openCell(cellX, cellY)
		}
	}

	// 右键点击标记/取消标记旗帜
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		if cellX >= 0 && cellX < GridWidth && cellY >= 0 && cellY < GridHeight {
			cell := &g.Grid[cellY][cellX]
			if !cell.IsOpen {
				cell.IsFlagged = !cell.IsFlagged
			}
		}
	}

	return nil
}

// Draw 将数据呈现为像素
func (g *Game) Draw(screen *ebiten.Image) {
	// 填充背景色
	screen.Fill(color.RGBA{0x30, 0x30, 0x30, 0xff})

	// 绘制网格
	for y := 0; y < GridHeight; y++ {
		for x := 0; x < GridWidth; x++ {
			g.drawCell(screen, x, y)
		}
	}

	// 显示游戏状态信息
	flagCount := 0
	for y := 0; y < GridHeight; y++ {
		for x := 0; x < GridWidth; x++ {
			if g.Grid[y][x].IsFlagged {
				flagCount++
			}
		}
	}

	msg := fmt.Sprintf("Mines: %d | Flags: %d\nLeft Click: Open | Right Click: Flag\nPress R to Restart", MineCount, flagCount)
	ebitenutil.DebugPrint(screen, msg)

	// 游戏结束提示
	if g.GameOver {
		var endMsg string
		if g.Won {
			endMsg = "\n\n\n       YOU WIN! Press R to restart"
		} else {
			endMsg = "\n\n\n       GAME OVER! Press R to restart"
		}
		ebitenutil.DebugPrint(screen, endMsg)
	}
}

// drawCell 绘制单个单元格
func (g *Game) drawCell(screen *ebiten.Image, x, y int) {
	cell := &g.Grid[y][x]
	px := float32(x * CellSize)
	py := float32(y * CellSize)
	size := float32(CellSize - 2)

	var cellColor color.RGBA

	if cell.IsOpen {
		if cell.IsMine {
			cellColor = color.RGBA{0xff, 0x00, 0x00, 0xff} // 红色地雷
		} else {
			cellColor = color.RGBA{0xcc, 0xcc, 0xcc, 0xff} // 灰色已揭开
		}
	} else if cell.IsFlagged {
		cellColor = color.RGBA{0xff, 0xa5, 0x00, 0xff} // 橙色旗帜
	} else {
		cellColor = color.RGBA{0x66, 0x99, 0xcc, 0xff} // 蓝色未揭开
	}

	// 绘制单元格背景
	vector.DrawFilledRect(screen, px+1, py+1, size, size, cellColor, false)

	// 绘制边框
	borderColor := color.RGBA{0x40, 0x40, 0x40, 0xff}
	vector.StrokeRect(screen, px+1, py+1, size, size, 1, borderColor, false)

	// 如果已揭开且有相邻地雷，显示数字
	if cell.IsOpen && !cell.IsMine && cell.Adjacent > 0 {
		numColors := []color.RGBA{
			{0x00, 0x00, 0xff, 0xff}, // 1 - 蓝
			{0x00, 0x80, 0x00, 0xff}, // 2 - 绿
			{0xff, 0x00, 0x00, 0xff}, // 3 - 红
			{0x00, 0x00, 0x80, 0xff}, // 4 - 深蓝
			{0x80, 0x00, 0x00, 0xff}, // 5 - 深红
			{0x00, 0x80, 0x80, 0xff}, // 6 - 青
			{0x00, 0x00, 0x00, 0xff}, // 7 - 黑
			{0x80, 0x80, 0x80, 0xff}, // 8 - 灰
		}
		_ = numColors // 简化版本，只显示数字
		numStr := fmt.Sprintf("%d", cell.Adjacent)
		ebitenutil.DebugPrintAt(screen, numStr, int(px)+15, int(py)+12)
	}

	// 如果是地雷且已揭开，显示 X
	if cell.IsOpen && cell.IsMine {
		ebitenutil.DebugPrintAt(screen, "X", int(px)+15, int(py)+12)
	}

	// 如果标记了旗帜，显示 F
	if cell.IsFlagged && !cell.IsOpen {
		ebitenutil.DebugPrintAt(screen, "F", int(px)+15, int(py)+12)
	}
}

// Layout 定义屏幕尺寸
func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return GridWidth * CellSize, GridHeight * CellSize
}

func main() {
	// 初始化窗口
	ebiten.SetWindowSize(GridWidth*CellSize, GridHeight*CellSize)
	ebiten.SetWindowTitle("扫雷 - Minesweeper")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	// 启动游戏循环
	game := NewGame()
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
