package main

import "math/rand"

func PathGraph(n int) *Graph {
	g := NewGraph()
	if n <= 0 { return g }
	for i := 0; i < n; i++ { g.AddNode(i) }
	for i := 0; i < n-1; i++ { g.AddEdge(i, i+1) }
	return g
}

func CycleGraph(n int) *Graph {
	if n < 3 { return PathGraph(n) }
	g := PathGraph(n)
	g.AddEdge(0, n-1)
	return g
}

func GridGraph(m, k int) *Graph {
	g := NewGraph()
	if m <= 0 || k <= 0 { return g }
	for i := 0; i < m*k; i++ { g.AddNode(i) }
	index := func(row, col int) int { return row*k + col }
	for row := 0; row < m; row++ {
		for col := 0; col < k; col++ {
			curr := index(row, col)
			if col+1 < k { g.AddEdge(curr, index(row, col+1)) }
			if row+1 < m { g.AddEdge(curr, index(row+1, col)) }
		}
	}
	return g
}

func StarGraph(n int) *Graph {
	g := NewGraph()
	if n <= 0 { return g }
	g.AddNode(0)
	for i := 1; i < n; i++ {
		g.AddNode(i)
		g.AddEdge(0, i)
	}
	return g
}

func CompleteGraph(n int) *Graph {
	g := NewGraph()
	if n <= 0 { return g }
	for i := 0; i < n; i++ { g.AddNode(i) }
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ { g.AddEdge(i, j) }
	}
	return g
}

func ErdosRenyiGraph(n int, p float64, seed int64) *Graph {
	g := NewGraph()
	if n <= 0 { return g }
	var rng *rand.Rand
	if seed >= 0 {
		rng = rand.New(rand.NewSource(seed))
	} else {
		rng = rand.New(rand.NewSource(rand.Int63()))
	}
	for i := 0; i < n; i++ { g.AddNode(i) }
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if rng.Float64() < p { g.AddEdge(i, j) }
		}
	}
	return g
}

func RandomTree(n int, seed int64) *Graph {
	g := NewGraph()
	if n <= 0 { return g }
	var rng *rand.Rand
	if seed >= 0 {
		rng = rand.New(rand.NewSource(seed))
	} else {
		rng = rand.New(rand.NewSource(rand.Int63()))
	}
	g.AddNode(0)
	for i := 1; i < n; i++ {
		parent := rng.Intn(i)
		g.AddNode(i)
		g.AddEdge(i, parent)
	}
	return g
}

func WheelGraph(n int) *Graph {
	if n < 4 { return CycleGraph(n) }
	g := NewGraph()
	g.AddNode(0)
	for i := 1; i < n; i++ {
		g.AddNode(i)
		g.AddEdge(0, i)
	}
	for i := 1; i < n-1; i++ { g.AddEdge(i, i+1) }
	g.AddEdge(n-1, 1)
	return g
}

func BipartiteGraph(m, n int) *Graph {
	g := NewGraph()
	if m <= 0 || n <= 0 { return g }
	for i := 0; i < m+n; i++ { g.AddNode(i) }
	for i := 0; i < m; i++ {
		for j := m; j < m+n; j++ { g.AddEdge(i, j) }
	}
	return g
}
