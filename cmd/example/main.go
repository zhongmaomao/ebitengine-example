package main

import (
	"fmt"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

// Game 结构体存储全局游戏状态
// 在 Unity 中这相当于 Scene + GameManager
type Game struct {
	Count   int     // 示例状态：一个计数器
	PlayerX float64 // 示例状态：玩家位置
}

// 1. Update: 处理输入和更新数据
func (g *Game) Update() error {
	g.Count++ // 每一帧增加计数

	// 简单的输入处理
	if ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		g.PlayerX += 2
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		g.PlayerX -= 2
	}

	return nil
}

// 2. Draw: 将数据呈现为像素
func (g *Game) Draw(screen *ebiten.Image) {
	// 填充背景色
	screen.Fill(color.RGBA{0x20, 0x20, 0x40, 0xff})

	// 打印调试信息 (Ebiten 自带的一个简单 debug 工具)
	msg := fmt.Sprintf("TPS: %0.2f\nCount: %d\nMove with Arrows", ebiten.ActualTPS(), g.Count)
	ebitenutil.DebugPrint(screen, msg)

	// 想象这里画了一个玩家 (用简单的方块代替)
	// vector.DrawFilledRect(...)
}

// 3. Layout: 定义屏幕尺寸
func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 640, 480
}

func main() {
	// 初始化窗口
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Ebiten Workflow Demo")

	// 启动游戏循环
	game := &Game{}
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
