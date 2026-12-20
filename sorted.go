package main

import "sort"

type SortedQueued []*Item

func (q *SortedQueued) Append(item *Item) {
	if q == nil {
		panic("queue is nil")
	}
	if item == nil {
		panic("item is nil")
	}

	*q = append(*q, item)
	sort.Slice(*q, func(i, j int) bool {
		return (*q)[i].Priority < (*q)[j].Priority
	})
}

func (q *SortedQueued) Pop() *Item {
	if q == nil {
		panic("queue is nil")
	}

	lastIndex := len(*q) - 1
	if lastIndex == -1 {
		return nil
	}

	value := (*q)[lastIndex]
	*q = (*q)[:lastIndex]
	return value
}

type UnsortedQueue []*Item

func (q *UnsortedQueue) Append(item *Item) {
	if q == nil {
		panic("queue is nil")
	}
	if item == nil {
		panic("item is nil")
	}

	(*q) = append((*q), item)
}

func (q *UnsortedQueue) Pop() *Item {
	if q == nil {
		panic("queue is nil")
	}

	if len(*q) == 0 {
		return nil
	}

	value := (*q)[0]
	if len(*q) == 1 {
		(*q) = (*q)[:0]
		return value
	}

	maxIndex := 0
	for i, item := range (*q)[1:] {
		if value.Priority < item.Priority {
			value = item
			maxIndex = i + 1
		}
	}

	lastIndex := len(*q) - 1
	if maxIndex == lastIndex {
		(*q) = (*q)[:lastIndex]
		return value
	}

	// swap maxIndex with last value
	(*q)[maxIndex], (*q)[lastIndex] = (*q)[lastIndex], (*q)[maxIndex]
	(*q) = (*q)[:lastIndex]
	return value
}
