package main

type Item struct {
	Priority int
}

type PriorityQueue interface {
	Append(*Item)
	Pop() *Item
}
