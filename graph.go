package main

// Graph - неориентированный граф (списки смежности)
type Graph struct {
	adj   map[int]map[int]struct{}
	nodes map[int]struct{}
}

func NewGraph() *Graph {
	return &Graph{
		adj:   make(map[int]map[int]struct{}),
		nodes: make(map[int]struct{}),
	}
}

func (g *Graph) AddNode(v int) {
	g.nodes[v] = struct{}{}
	if _, exists := g.adj[v]; !exists {
		g.adj[v] = make(map[int]struct{})
	}
}

func (g *Graph) AddEdge(u, v int) {
	g.AddNode(u)
	g.AddNode(v)
	g.adj[u][v] = struct{}{}
	g.adj[v][u] = struct{}{}
}

func (g *Graph) HasEdge(u, v int) bool {
	if neighbors, exists := g.adj[u]; exists {
		_, hasEdge := neighbors[v]
		return hasEdge
	}
	return false
}

func (g *Graph) Neighbors(v int) map[int]struct{} {
	if neighbors, exists := g.adj[v]; exists {
		return neighbors
	}
	return make(map[int]struct{})
}

func (g *Graph) NodesList() []int {
	result := make([]int, 0, len(g.nodes))
	for v := range g.nodes {
		result = append(result, v)
	}
	return result
}

func (g *Graph) NodeCount() int {
	return len(g.nodes)
}

func (g *Graph) EdgeCount() int {
	count := 0
	for _, neighbors := range g.adj {
		count += len(neighbors)
	}
	return count / 2
}

func (g *Graph) Edges() [][2]int {
	seen := make(map[[2]int]struct{})
	var edges [][2]int
	for u, neighbors := range g.adj {
		for v := range neighbors {
			edge := [2]int{min(u, v), max(u, v)}
			if _, exists := seen[edge]; !exists {
				seen[edge] = struct{}{}
				edges = append(edges, edge)
			}
		}
	}
	return edges
}

func (g *Graph) Copy() *Graph {
	newGraph := NewGraph()
	for v := range g.nodes {
		newGraph.AddNode(v)
	}
	for u, neighbors := range g.adj {
		for v := range neighbors {
			if u < v {
				newGraph.AddEdge(u, v)
			}
		}
	}
	return newGraph
}

// IsConnected проверяет связность подмножества вершин
func (g *Graph) IsConnected(nodeSet map[int]struct{}) bool {
	if len(nodeSet) <= 1 {
		return true
	}
	var start int
	for v := range nodeSet {
		start = v
		break
	}
	visited := make(map[int]struct{})
	queue := []int{start}
	visited[start] = struct{}{}

	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		for v := range g.adj[u] {
			if _, inSet := nodeSet[v]; inSet {
				if _, seen := visited[v]; !seen {
					visited[v] = struct{}{}
					queue = append(queue, v)
				}
			}
		}
	}
	return len(visited) == len(nodeSet)
}

// IsDominatingSet проверяет, является ли множество доминирующим
func (g *Graph) IsDominatingSet(candidateSet map[int]struct{}) bool {
	if len(candidateSet) == 0 && len(g.nodes) > 0 {
		return false
	}
	dominated := make(map[int]struct{})
	for v := range candidateSet {
		dominated[v] = struct{}{}
	}
	for v := range candidateSet {
		for u := range g.adj[v] {
			dominated[u] = struct{}{}
		}
	}
	for v := range g.nodes {
		if _, ok := dominated[v]; !ok {
			return false
		}
	}
	return true
}

// ClosedNeighborhood возвращает N[v]
func (g *Graph) ClosedNeighborhood(v int) map[int]struct{} {
	result := make(map[int]struct{})
	result[v] = struct{}{}
	for u := range g.adj[v] {
		result[u] = struct{}{}
	}
	return result
}

// ClosedNeighborhoodSet возвращает N[S]
func (g *Graph) ClosedNeighborhoodSet(nodeSet map[int]struct{}) map[int]struct{} {
	result := make(map[int]struct{})
	for v := range nodeSet {
		result[v] = struct{}{}
		for u := range g.adj[v] {
			result[u] = struct{}{}
		}
	}
	return result
}

// --- Утилиты для множеств ---

func setUnion(a, b map[int]struct{}) map[int]struct{} {
	result := make(map[int]struct{}, len(a)+len(b))
	for v := range a {
		result[v] = struct{}{}
	}
	for v := range b {
		result[v] = struct{}{}
	}
	return result
}

func setDifference(a, b map[int]struct{}) map[int]struct{} {
	result := make(map[int]struct{})
	for v := range a {
		if _, exists := b[v]; !exists {
			result[v] = struct{}{}
		}
	}
	return result
}

func setIntersection(a, b map[int]struct{}) map[int]struct{} {
	result := make(map[int]struct{})
	if len(a) > len(b) {
		a, b = b, a
	}
	for v := range a {
		if _, exists := b[v]; exists {
			result[v] = struct{}{}
		}
	}
	return result
}

func setContains(set map[int]struct{}, v int) bool {
	_, exists := set[v]
	return exists
}

func setIsSubset(a, b map[int]struct{}) bool {
	for v := range a {
		if _, exists := b[v]; !exists {
			return false
		}
	}
	return true
}

func setEqual(a, b map[int]struct{}) bool {
	if len(a) != len(b) {
		return false
	}
	return setIsSubset(a, b)
}

func setCopy(s map[int]struct{}) map[int]struct{} {
	result := make(map[int]struct{}, len(s))
	for v := range s {
		result[v] = struct{}{}
	}
	return result
}

func setFromSlice(slice []int) map[int]struct{} {
	result := make(map[int]struct{}, len(slice))
	for _, v := range slice {
		result[v] = struct{}{}
	}
	return result
}

func setToSlice(set map[int]struct{}) []int {
	result := make([]int, 0, len(set))
	for v := range set {
		result = append(result, v)
	}
	return result
}

func setAdd(set map[int]struct{}, v int) map[int]struct{} {
	result := setCopy(set)
	result[v] = struct{}{}
	return result
}

func setAddMultiple(set map[int]struct{}, values ...int) map[int]struct{} {
	result := setCopy(set)
	for _, v := range values {
		result[v] = struct{}{}
	}
	return result
}
