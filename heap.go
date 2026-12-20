package main

import "math"

type Heap []*Item

func NewHeap() *Heap {
	return &Heap{}
}

func (h *Heap) Append(item *Item) {
	if h == nil {
		panic("heap is nil")
	}
	if item == nil {
		panic("item is nil")
	}

	*h = append(*h, item)

	// need to move item to the right place
	i := len(*h) - 1
	for i != 0 {
		parentIndex := int(math.Floor(float64((i - 1) / 2)))
		parent := (*h)[parentIndex]
		value := (*h)[i]
		if value.Priority > parent.Priority {
			// swap parent with value
			(*h)[i], (*h)[parentIndex] = (*h)[parentIndex], (*h)[i]
		}
		i = parentIndex
	}
}

func (h *Heap) Pop() *Item {
	if h == nil {
		panic("heap is nil")
	}

	lastIndex := len(*h) - 1
	if lastIndex == -1 {
		return nil
	}

	value := (*h)[0]
	if lastIndex == 0 {
		(*h) = (*h)[:0]
		return value
	}

	// swap first element with last
	(*h)[0], (*h)[lastIndex] = (*h)[lastIndex], (*h)[0]

	// trim off last
	*h = (*h)[:lastIndex]

	// bubble down value
	i := 0
	for {
		leftIndex := 2*i + 1
		if leftIndex > len(*h)-1 {
			// no more children
			break
		}
		leftChild := (*h)[2*i+1]

		// right child could not exist, so keep as nil if needed
		rightIndex := 2*i + 2
		var rightChild *Item
		if rightIndex <= len(*h)-1 {
			rightChild = (*h)[2*i+2]
		}

		// first we need to compare the parent against both child values
		// if children are already lower, we exit
		if (*h)[i].Priority >= leftChild.Priority {
			if rightChild == nil {
				break
			}
			if (*h)[i].Priority >= rightChild.Priority {
				break
			}
		}

		// right child could still be nil
		// if so, we know to just swap with the left
		if rightChild == nil {
			(*h)[i], (*h)[2*i+1] = (*h)[2*i+1], (*h)[i]
			break
		}

		// now we know parent is smaller than both values
		if leftChild.Priority >= rightChild.Priority {
			// left child swaps with parent
			(*h)[i], (*h)[2*i+1] = (*h)[2*i+1], (*h)[i]
			i = 2*i + 1
		} else if leftChild.Priority <= rightChild.Priority {
			// right child swaps with parent
			(*h)[i], (*h)[2*i+2] = (*h)[2*i+2], (*h)[i]
			i = 2*i + 2
		}
	}

	return value
}
