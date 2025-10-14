package main

import (
	"image/color"
	"math/rand/v2"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Node struct {
	ID     int
	Color  color.RGBA
	Value  string
	Image  *rl.Texture2D
	X, Y   float32
	VX, VY float32

	Parent *Node
	Edges  []*Node
}

type Link struct {
	A, B *Node
}

type Graph struct {
	Nodes []*Node
	Links []Link
}

func NewGraph(studio Studio) (*Graph, *Node) {
	var nodes []*Node
	var links []Link
	var voiceActorNodeMap = map[int]*Node{}

	studioNode := &Node{
		ID:    studio.Id,
		Value: studio.Name,
		Image: nil,
		X:     1200 / 2,
		Y:     900 / 2,
		Color: rl.Black,
	}
	nodes = append(nodes, studioNode)

	for _, anime := range studio.Animes {
		if len(anime.Characters) == 0 {
			continue
		}

		animeNode := &Node{
			ID:     anime.Id,
			Value:  anime.Title,
			Image:  FetchRemoteImage(anime.CoverImage),
			X:      rand.Float32() * 1200,
			Y:      rand.Float32() * 900,
			Color:  rl.Red,
			Parent: studioNode,
		}
		nodes = append(nodes, animeNode)
		links = append(links, LinkNodes(studioNode, animeNode))

		for _, character := range anime.Characters {
			for _, voiceActor := range character.VoiceActors {
				voiceActorNode, ok := voiceActorNodeMap[voiceActor.Id]
				if !ok {
					voiceActorNode = &Node{
						ID:     voiceActor.Id,
						Value:  voiceActor.Name,
						Image:  nil,
						X:      rand.Float32() * 1200,
						Y:      rand.Float32() * 900,
						Color:  rl.Blue,
						Parent: animeNode,
					}
					nodes = append(nodes, voiceActorNode)
					voiceActorNodeMap[voiceActor.Id] = voiceActorNode
				}

				// todo check if voiceactor already worked on this anime, if so dont link it again
				links = append(links, LinkNodes(animeNode, voiceActorNode))
			}
		}
	}

	return &Graph{Nodes: nodes, Links: links}, studioNode
}

func LinkNodes(a, b *Node) Link {
	a.Edges = append(a.Edges, b)
	b.Edges = append(b.Edges, a)
	return Link{a, b}
}
