package main

func BreadthFirstSearch(start *Node, target string) *Node {
	var queue = NewQueue([]*Node{})
	var exploredNodes = map[*Node]bool{
		start: true,
	}

	queue.Enqueue(start)

	for !queue.IsEmpty() {
		node := queue.Dequeue()
		if node.Value == target {
			return node
		}

		for _, edge := range node.Edges {
			_, isExplored := exploredNodes[edge]
			if isExplored {
				continue
			}

			exploredNodes[edge] = true
			queue.Enqueue(edge)
		}
	}

	return nil
}
