package main

import (
	"fmt"
	"math"
	"math/rand/v2"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const repulsion = 300.0
const repulsionAnime = 500.0

func applyRepulsion(nodes []*Node) {
	for i := range nodes {
		for j := i + 1; j < len(nodes); j++ {
			dx := nodes[j].X - nodes[i].X
			dy := nodes[j].Y - nodes[i].Y
			distSq := dx*dx + dy*dy + 0.1 // avoid division by zero
			var force float32 = 0
			if nodes[i].Image != nil {
				force = repulsionAnime / distSq
			} else {
				force = repulsion / distSq
			}

			dist := float32(math.Sqrt(float64(distSq)))
			nx, ny := dx/dist, dy/dist

			nodes[i].VX -= nx * force
			nodes[i].VY -= ny * force
			nodes[j].VX += nx * force
			nodes[j].VY += ny * force
		}
	}
}

func AddNode(graph *Graph) {
	if len(graph.Nodes) == 0 {
		return
	}
	node := &Node{
		ID: len(graph.Nodes),
		X:  rand.Float32() * 1200,
		Y:  rand.Float32() * 900,
	}
	graph.Nodes = append(graph.Nodes, node)
	graph.Links = append(graph.Links, Link{graph.Nodes[rand.IntN(len(graph.Nodes)-1)], node})
}

const springLength = 140.0
const springK = 0.009

func applySprings(links []Link) {
	for _, l := range links {
		dx := l.B.X - l.A.X
		dy := l.B.Y - l.A.Y
		dist := float32(math.Sqrt(float64(dx*dx + dy*dy)))
		force := springK * (dist - springLength)
		nx, ny := dx/dist, dy/dist

		l.A.VX += nx * force
		l.A.VY += ny * force
		l.B.VX -= nx * force
		l.B.VY -= ny * force
	}
}

const damping = 0.9

func updateNodes(nodes []*Node) {
	for i := range nodes {
		nodes[i].VX *= damping
		nodes[i].VY *= damping
		nodes[i].X += nodes[i].VX
		nodes[i].Y += nodes[i].VY
	}
}

func main() {
	studio := Fetch()

	rl.SetTargetFPS(60)

	screenWidth := int32(1200)
	screenHeight := int32(900)
	rl.SetConfigFlags(rl.FlagWindowResizable)
	rl.InitWindow(screenWidth, screenHeight, "Force Graph - Go + Raylib")
	defer rl.CloseWindow()

	graph, studioNode := NewGraph(studio)
	start := BreadthFirstSearch(studioNode, "Mao Ichimichi")
	end := BreadthFirstSearch(start, "Yuuichirou Umehara")
	fmt.Println(end)

	camera := rl.Camera2D{}
	camera.Zoom = 1.0
	camera.Target = rl.NewVector2(0, 0)

	dragging := false
	lastMouse := rl.GetMousePosition()

	for !rl.WindowShouldClose() {
		mouseWheel := rl.GetMouseWheelMove()
		if mouseWheel != 0 {
			camera.Zoom += mouseWheel * 0.1
			if camera.Zoom < 0.1 {
				camera.Zoom = 0.1
			}
		}

		if rl.IsMouseButtonPressed(rl.MouseButtonMiddle) {
			dragging = true
			lastMouse = rl.GetMousePosition()
		}
		if rl.IsMouseButtonReleased(rl.MouseButtonMiddle) {
			dragging = false
		}
		if dragging {
			mouse := rl.GetMousePosition()
			delta := rl.Vector2Subtract(lastMouse, mouse)
			camera.Target = rl.Vector2Add(camera.Target, rl.Vector2Scale(delta, 1/camera.Zoom))
			lastMouse = mouse
		}

		applyRepulsion(graph.Nodes)
		applySprings(graph.Links)
		updateNodes(graph.Nodes)

		rl.BeginDrawing()
		rl.ClearBackground(rl.RayWhite)

		rl.BeginMode2D(camera)

		for _, l := range graph.Links {
			rl.DrawLine(int32(l.A.X), int32(l.A.Y), int32(l.B.X), int32(l.B.Y), rl.Fade(rl.Black, 0.42))
		}
		for _, n := range graph.Nodes {
			if n.Image == nil {
				rl.DrawCircle(int32(n.X), int32(n.Y), 6, n.Color)
				rl.DrawText(n.Value, int32(n.X), int32(n.Y)+8, 12, rl.Black)
			} else {
				texture := *n.Image
				targetWidth := float32(40)
				aspect := float32(texture.Height) / float32(texture.Width)
				targetHeight := targetWidth * aspect

				src := rl.NewRectangle(0, 0, float32(texture.Width), float32(texture.Height))
				dst := rl.NewRectangle(
					float32(n.X)-targetWidth/2,
					float32(n.Y)-targetHeight/2,
					targetWidth,
					targetHeight,
				)

				rl.DrawTexturePro(texture, src, dst, rl.NewVector2(0, 0), 0, rl.White)
				rl.DrawText(n.Value, int32(n.X)-int32(targetWidth/2), int32(n.Y)+((int32(targetHeight)/2)+2), 12, rl.Black)
			}

		}

		rl.EndMode2D()

		rl.EndDrawing()
	}
}
