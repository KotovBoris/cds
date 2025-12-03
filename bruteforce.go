package main

// BruteForceSolver - полный перебор всех подмножеств
type BruteForceSolver struct {
	graph *Graph
}

func NewBruteForceSolver(g *Graph) *BruteForceSolver {
	return &BruteForceSolver{graph: g}
}

func (bf *BruteForceSolver) FindCDS() []int {
	nodes := bf.graph.NodesList()
	n := len(nodes)
	if n == 0 {
		return []int{}
	}
	if n == 1 {
		return nodes
	}
	if !bf.graph.IsConnected(bf.graph.nodes) {
		return nil
	}

	for k := 1; k <= n; k++ {
		combs := generateCombinations(nodes, k)
		for _, subset := range combs {
			sm := setFromSlice(subset)
			if bf.graph.IsConnected(sm) && bf.graph.IsDominatingSet(sm) {
				return subset
			}
		}
	}
	return nil
}

func generateCombinations(items []int, k int) [][]int {
	if k == 0 {
		return [][]int{{}}
	}
	if k > len(items) {
		return nil
	}
	var result [][]int
	var backtrack func(int, []int)
	backtrack = func(start int, current []int) {
		if len(current) == k {
			tmp := make([]int, k)
			copy(tmp, current)
			result = append(result, tmp)
			return
		}
		for i := start; i < len(items); i++ {
			current = append(current, items[i])
			backtrack(i+1, current)
			current = current[:len(current)-1]
		}
	}
	backtrack(0, []int{})
	return result
}
