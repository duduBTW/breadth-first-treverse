package main

type Queue struct {
	data []*Node
}

func NewQueue(data []*Node) Queue {
	return Queue{
		data: data,
	}
}

func (queue *Queue) Dequeue() *Node {
	next := queue.data[0]
	queue.data = queue.data[1:]
	return next
}

func (queue *Queue) Enqueue(node *Node) {
	queue.data = append(queue.data, node)
}

func (queue *Queue) IsEmpty() bool {
	return len(queue.data) == 0
}
