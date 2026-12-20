package main

import (
	"fmt"
	"image/color"
	"math/rand/v2"
	"time"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

const (
	MaxX      = 1000000
	DeltaX    = 1000
	RandRange = 100
)

type TestResults struct {
	X               []float64
	HeapResults     RunResults
	SortedResults   RunResults
	UnsortedResults RunResults
}

type RunResults struct {
	AppendTimes []float64
	PopTimes    []float64
}

func main() {
	// we want to create graphable data
	// x-axis: number of items appended
	// y-axis: time taken to append x items

	results := TestResults{}

	// build x values of n, using log growth
	x := []float64{}
	for i := 1; i <= MaxX; i = i + DeltaX {
		fmt.Printf("Generated x value: %v\n", i)
		x = append(x, float64(i))
	}
	results.X = x

	// for every x, calculate y

	// 1. heap queue
	heapResults := RunResults{}
	for _, xValue := range x {
		fmt.Printf("Calculating append/pop heap times for n = %v\n", xValue)
		appendTime, popTime := measureHeapTimes(NewHeap(), int(xValue))
		heapResults.AppendTimes = append(heapResults.AppendTimes, appendTime)
		heapResults.PopTimes = append(heapResults.PopTimes, popTime)
		fmt.Printf("Append time: %v ms, Pop time: %v ms (n=%v)\n", appendTime, popTime, xValue)
	}
	results.HeapResults = heapResults
	plotResults(results.X, results.HeapResults, "Heap", "heap_graph.png")

	// 2. sorted queue
	sortedResults := RunResults{}
	for _, xValue := range x {
		fmt.Printf("Calculating append/pop heap times for n = %v\n", xValue)
		appendTime, popTime := measureHeapTimes(&SortedQueued{}, int(xValue))
		sortedResults.AppendTimes = append(sortedResults.AppendTimes, appendTime)
		sortedResults.PopTimes = append(sortedResults.PopTimes, popTime)
		fmt.Printf("Append time: %v ms, Pop time: %v ms (n=%v)\n", appendTime, popTime, xValue)
	}
	results.SortedResults = sortedResults
	plotResults(results.X, results.SortedResults, "Sorted Queue", "sorted_graph.png")

	// 1. sorted queue
	unsortedResults := RunResults{}
	for _, xValue := range x {
		fmt.Printf("Calculating append/pop heap times for n = %v\n", xValue)
		appendTime, popTime := measureHeapTimes(&UnsortedQueue{}, int(xValue))
		unsortedResults.AppendTimes = append(unsortedResults.AppendTimes, appendTime)
		unsortedResults.PopTimes = append(unsortedResults.PopTimes, popTime)
		fmt.Printf("Append time: %v ms, Pop time: %v ms (n=%v)\n", appendTime, popTime, xValue)
	}
	results.UnsortedResults = unsortedResults
	plotResults(results.X, results.UnsortedResults, "Sorted Queue", "unsorted_graph.png")
}

func plotResults(x []float64, results RunResults, queueName string, fileName string) {
	p := plot.New()
	p.Title.Text = fmt.Sprintf("%s Performance", queueName)
	p.X.Label.Text = "Number of Items"
	p.Y.Label.Text = "Time (ms)"

	// Append times
	appendPts := make(plotter.XYs, len(x))
	for i := range x {
		appendPts[i].X = x[i]
		appendPts[i].Y = results.AppendTimes[i]
	}
	appendLine, err := plotter.NewLine(appendPts)
	if err != nil {
		panic(err)
	}
	appendLine.Color = color.RGBA{R: 255, A: 255} // Red for append
	p.Add(appendLine)
	p.Legend.Add("Append Time", appendLine)

	// Pop times
	popPts := make(plotter.XYs, len(x))
	for i := range x {
		popPts[i].X = x[i]
		popPts[i].Y = results.PopTimes[i]
	}
	popLine, err := plotter.NewLine(popPts)
	if err != nil {
		panic(err)
	}
	popLine.Color = color.RGBA{B: 255, A: 255} // Blue for pop
	p.Add(popLine)
	p.Legend.Add("Pop Time", popLine)

	// Save the plot to a PNG file
	if err := p.Save(6*vg.Inch, 4*vg.Inch, fileName); err != nil {
		panic(err)
	}

	fmt.Printf("Plot saved to %s\n", fileName)
}

func measureHeapTimes(queue PriorityQueue, n int) (float64, float64) {
	items := []*Item{}
	for i := 0; i < n; i++ {
		items = append(items, &Item{Priority: rand.IntN(100)})
	}

	// measure time to append all
	startTime := time.Now()
	for _, item := range items {
		queue.Append(item)
	}
	endTime := time.Now()
	appendTime := float64(endTime.Sub(startTime)) / 1e6

	// measure time to pop all
	startTime = time.Now()
	for {
		if queue.Pop() == nil {
			break
		}
	}
	endTime = time.Now()

	popTime := float64(endTime.Sub(startTime)) / 1e6

	return appendTime, popTime
}
