package main

import (
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// ==========================================
// 1. 基础架构：UI 节点 (类似 Unity GameObject)
// ==========================================

type UINode struct {
	// 基础变换
	X, Y, W, H float64

	// 样式状态
	Color        color.RGBA
	CurrentScale float64 // 用于动画
	TargetScale  float64 // 目标缩放值

	// 交互状态
	IsHovered   bool
	IsDragging  bool
	DragOffsetX float64
	DragOffsetY float64

	// 事件回调 (类似 Unity EventTrigger)
	OnClick func(n *UINode)
}

// NewUINode 创建一个新节点
func NewUINode(x, y, w, h float64, c color.RGBA) *UINode {
	return &UINode{
		X: x, Y: y, W: w, H: h,
		Color:        c,
		CurrentScale: 1.0,
		TargetScale:  1.0,
	}
}

// Update 处理自身的逻辑（动画、状态更新）
// 注意：输入检测通常由管理器统一处理，这里只处理状态带来的副作用
func (n *UINode) Update() {
	// --- 核心：Lerp 动画实现现代感 ---
	// 这一步让缩放不再是瞬间完成，而是以 0.2 的速度平滑过渡
	// Unity 中通常用 Mathf.Lerp，这里手动实现
	n.CurrentScale += (n.TargetScale - n.CurrentScale) * 0.2
}

// Draw 绘制自身
func (n *UINode) Draw(screen *ebiten.Image) {
	// 计算基于中心点的缩放
	centerX := n.X + n.W/2
	centerY := n.Y + n.H/2

	scaledW := n.W * n.CurrentScale
	scaledH := n.H * n.CurrentScale

	drawX := centerX - scaledW/2
	drawY := centerY - scaledH/2

	// 根据状态改变颜色亮度 (简单的视觉反馈)
	drawColor := n.Color
	if n.IsDragging {
		drawColor.R = uint8(float64(drawColor.R) * 0.8)
		drawColor.G = uint8(float64(drawColor.G) * 0.8)
		drawColor.B = uint8(float64(drawColor.B) * 0.8)
	}

	// 绘制圆角矩形 (更现代)
	vector.FillRect(screen, float32(drawX), float32(drawY), float32(scaledW), float32(scaledH), drawColor, true)
}

// Contains 检测点是否在矩形内
func (n *UINode) Contains(x, y float64) bool {
	return x >= n.X && x <= n.X+n.W && y >= n.Y && y <= n.Y+n.H
}

// ==========================================
// 2. 核心架构：输入管理器 (类似 Unity EventSystem)
// ==========================================

type Game struct {
	Nodes []*UINode // 场景中的所有对象
}

func (g *Game) Update() error {
	mx, my := ebiten.CursorPosition()
	cursorX, cursorY := float64(mx), float64(my)
	isPressed := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	isJustPressed := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)

	// --- 输入处理流水线 ---

	// 1. 处理拖拽中 (Dragging)
	// 如果有物体正在被拖拽，锁定它，忽略其他 Hover
	var draggingNode *UINode
	for _, node := range g.Nodes {
		if node.IsDragging {
			draggingNode = node
			break
		}
	}

	if draggingNode != nil {
		if isPressed {
			// 继续拖拽
			draggingNode.X = cursorX - draggingNode.DragOffsetX
			draggingNode.Y = cursorY - draggingNode.DragOffsetY
			draggingNode.TargetScale = 1.1 // 保持放大
		} else {
			// 释放拖拽
			draggingNode.IsDragging = false
			draggingNode.TargetScale = 1.0 // 恢复原状
		}
	} else {
		// 2. 处理点击和悬停 (Hover & Click)
		// 关键：倒序遍历 (Z-Order)，确保先检测最上层的元素
		foundHover := false
		for i := len(g.Nodes) - 1; i >= 0; i-- {
			node := g.Nodes[i]
			node.Update() // 更新动画

			// 如果已经被上层遮挡，且没有正在处理悬停，则后续的都不处理悬停
			if foundHover {
				node.IsHovered = false
				node.TargetScale = 1.0
				continue
			}

			if node.Contains(cursorX, cursorY) {
				foundHover = true // 标记已找到最上层，阻断下层
				node.IsHovered = true
				node.TargetScale = 1.1 // 悬停放大效果

				// 处理点击开始
				if isJustPressed {
					node.IsDragging = true
					node.DragOffsetX = cursorX - node.X
					node.DragOffsetY = cursorY - node.Y
					// 触发回调
					if node.OnClick != nil {
						node.OnClick(node)
					}

					// 简单的层级提升：把被点击的物体移到切片末尾（最上层）
					g.Nodes = append(g.Nodes[:i], g.Nodes[i+1:]...)
					g.Nodes = append(g.Nodes, node)
					// 既然重组了切片，直接跳出循环避免索引错误
					break
				}
			} else {
				node.IsHovered = false
				node.TargetScale = 1.0
			}
		}
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{240, 240, 245, 255}) // 浅灰背景

	// 正序绘制：索引 0 在最底下，索引最大在最上面
	for _, node := range g.Nodes {
		node.Draw(screen)
	}
}

func (g *Game) Layout(w, h int) (int, int) {
	return 800, 600
}

func main() {
	game := &Game{
		Nodes: []*UINode{},
	}

	// 添加几个测试节点
	// 红色方块
	n1 := NewUINode(100, 100, 100, 100, color.RGBA{255, 100, 100, 255})
	n1.OnClick = func(n *UINode) { log.Println("Clicked Red!") }

	// 蓝色方块
	n2 := NewUINode(150, 150, 120, 80, color.RGBA{100, 100, 255, 255})
	n2.OnClick = func(n *UINode) { log.Println("Clicked Blue!") }

	// 绿色方块
	n3 := NewUINode(400, 300, 150, 150, color.RGBA{100, 255, 100, 255})

	game.Nodes = append(game.Nodes, n1, n2, n3)

	ebiten.SetWindowSize(800, 600)
	ebiten.SetWindowTitle("Modern UI Workflow in Ebitengine")
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
