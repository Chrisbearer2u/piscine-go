package piscine

type NodeI struct {
	Data int
	Next *NodeI
}

func ListSort(l *NodeI) *NodeI {
	if l == nil || l.Next == nil {
		return l
	}

	var sorted *NodeI
	current := l

	for current != nil {
		next := current.Next
		sorted = sortedInsert(sorted, current)
		current = next
	}

	return sorted
}

func sortedInsert(sorted *NodeI, newNode *NodeI) *NodeI {
	if sorted == nil || newNode.Data <= sorted.Data {
		newNode.Next = sorted
		return newNode
	}

	current := sorted
	for current.Next != nil && current.Next.Data < newNode.Data {
		current = current.Next
	}

	newNode.Next = current.Next
	current.Next = newNode
	return sorted
}
