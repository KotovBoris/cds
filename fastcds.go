package main

import (
	"math"
	"sort"
)

// FastCDSSolver - эффективный алгоритм с редукцией и ветвлением
type FastCDSSolver struct {
	graph *Graph
	memo  map[string]*[]int
}

func NewFastCDSSolver(g *Graph) *FastCDSSolver {
	return &FastCDSSolver{
		graph: g,
		memo:  make(map[string]*[]int),
	}
}

func (f *FastCDSSolver) FindCDS() []int {
	nodes := f.graph.NodesList()
	n := len(nodes)

	if n == 0 {
		return []int{}
	}

	if n == 1 {
		return nodes
	}

	allNodes := f.graph.nodes
	if !f.graph.IsConnected(allNodes) {
		return nil
	}

	for _, v := range nodes {
		singleton := map[int]struct{}{v: {}}
		if f.graph.IsDominatingSet(singleton) && f.graph.IsConnected(singleton) {
			return []int{v}
		}
	}

	var bestCDS []int
	bestSize := math.MaxInt

	edges := f.graph.Edges()
	for _, edge := range edges {
		u, v := edge[0], edge[1]
		initialS := map[int]struct{}{u: {}, v: {}}
		initialD := make(map[int]struct{})

		solution := f.recursiveFindCDS(initialS, initialD)
		if solution != nil && len(*solution) < bestSize {
			bestSize = len(*solution)
			bestCDS = *solution
		}
	}

	if bestSize == math.MaxInt {
		return nil
	}

	return bestCDS
}

func (f *FastCDSSolver) recursiveFindCDS(S, D map[int]struct{}) *[]int {
	// Мемоизация
	key := stateKey(S, D)
	if cached, exists := f.memo[key]; exists {
		return cached
	}

	freeNodes := f.getFreeNodes(S)

	// Успех: все покрыты
	if len(freeNodes) == 0 {
		if f.graph.IsConnected(S) {
			result := setToSliceSorted(S)
			f.memo[key] = &result
			return &result
		}
		f.memo[key] = nil
		return nil
	}

	A := f.getAvailableNodes(S, D)
	if len(A) == 0 {
		f.memo[key] = nil
		return nil
	}

	// === Правила Редукции ===
	S, D = f.applyReductionRules(S, D)

	// Пересчет после редукции
	freeNodes = f.getFreeNodes(S)
	if len(freeNodes) == 0 {
		if f.graph.IsConnected(S) {
			result := setToSliceSorted(S)
			f.memo[key] = &result
			return &result
		}
		f.memo[key] = nil
		return nil
	}

	A = f.getAvailableNodes(S, D)
	if len(A) == 0 {
		f.memo[key] = nil
		return nil
	}

	candidates := f.getCandidates(S, A)
	if len(candidates) == 0 {
		f.memo[key] = nil
		return nil
	}

	// === Правила Ветвления ===
	result := f.applyBranchingRules(S, D, candidates, freeNodes, A)
	f.memo[key] = result
	return result
}

func (f *FastCDSSolver) applyReductionRules(S, D map[int]struct{}) (map[int]struct{}, map[int]struct{}) {
	changed := true
	for changed {
		changed = false
		A := f.getAvailableNodes(S, D)
		if len(A) == 0 {
			break
		}
		freeNodes := f.getFreeNodes(S)
		if len(freeNodes) == 0 {
			break
		}
		candidates := f.getCandidates(S, A)

		// Правило R1: выбор "обещающей" вершины
		promiseNode := f.findPromiseNode(candidates, S, A, freeNodes)
		if promiseNode != -1 {
			S = setAdd(S, promiseNode)
			changed = true
			continue
		}

		// Правило R2: отбрасывание менее полезного кандидата
		discardNode := f.findDominatedCandidate(candidates, freeNodes)
		if discardNode != -1 {
			D = setAdd(D, discardNode)
			changed = true
			continue
		}

		// Правило R3: отбрасывание бесполезной вершины
		uselessNode := f.findUselessNode(A, freeNodes)
		if uselessNode != -1 {
			D = setAdd(D, uselessNode)
			changed = true
			continue
		}
	}
	return S, D
}

func (f *FastCDSSolver) applyBranchingRules(S, D map[int]struct{}, candidates []int, freeNodes map[int]struct{}, A map[int]struct{}) *[]int {
	var bestSolution *[]int
	bestSize := math.MaxInt

	updateBest := func(sol *[]int) {
		if sol != nil && len(*sol) < bestSize {
			bestSize = len(*sol)
			bestSolution = sol
		}
	}
	sort.Ints(candidates)

	for _, v := range candidates {
		dominatedFree := f.getDominatedFreeNodes(v, freeNodes)
		numDominatedFree := len(dominatedFree)

		// Случай A: v доминирует >= 3 свободных
		if numDominatedFree >= 3 {
			sol1 := f.recursiveFindCDS(setAdd(S, v), D) // берем v
			updateBest(sol1)
			sol2 := f.recursiveFindCDS(S, setAdd(D, v)) // не берем v
			updateBest(sol2)
			return bestSolution
		}

		// Случай B: v доминирует ровно 1 свободную
		if numDominatedFree == 1 {
			w := setToSlice(dominatedFree)[0]
			U := f.computeU(w, v, A)

			sol1 := f.recursiveFindCDS(S, setAdd(D, v)) // отбросить v
			updateBest(sol1)

			if !setContains(D, w) {
				sol2 := f.recursiveFindCDS(setAddMultiple(S, v, w), D) // берем v и w
				updateBest(sol2)
			}
			// берем v, отбрасываем w и U
			newD := setAdd(D, w)
			for u := range U {
				newD = setAdd(newD, u)
			}
			sol3 := f.recursiveFindCDS(setAdd(S, v), newD)
			updateBest(sol3)
			return bestSolution
		}

		// Случай C: v доминирует ровно 2 свободных
		if numDominatedFree == 2 {
			dSlice := setToSlice(dominatedFree)
			w1, w2 := dSlice[0], dSlice[1]
			U1 := f.computeU(w1, v, A)
			U2 := f.computeU(w2, v, A)

			sol1 := f.recursiveFindCDS(S, setAdd(D, v)) // отбросить v
			updateBest(sol1)

			if !setContains(D, w1) {
				sol2 := f.recursiveFindCDS(setAddMultiple(S, v, w1), D)
				updateBest(sol2)
			}
			if !setContains(D, w2) {
				sol3 := f.recursiveFindCDS(setAddMultiple(S, v, w2), setAdd(D, w1))
				updateBest(sol3)
			}
			// Ветка 4
			newD4 := setAddMultiple(D, w1, w2)
			for u := range U1 {
				newD4 = setAdd(newD4, u)
			}
			sol4 := f.recursiveFindCDS(setAdd(S, v), newD4)
			updateBest(sol4)
			// Ветка 5
			if !f.graph.HasEdge(w1, w2) || (setContains(D, w1) && setContains(D, w2)) {
				newD5 := setAddMultiple(D, w1, w2)
				for u := range U2 {
					newD5 = setAdd(newD5, u)
				}
				sol5 := f.recursiveFindCDS(setAdd(S, v), newD5)
				updateBest(sol5)
			}
			return bestSolution
		}
	}

	// Простое ветвление (fallback)
	if len(candidates) > 0 {
		v := candidates[0]
		updateBest(f.recursiveFindCDS(setAdd(S, v), D))
		updateBest(f.recursiveFindCDS(S, setAdd(D, v)))
	}
	return bestSolution
}

// --- Хелперы для солвера ---

func (f *FastCDSSolver) getFreeNodes(S map[int]struct{}) map[int]struct{} {
	return setDifference(f.graph.nodes, f.graph.ClosedNeighborhoodSet(S))
}

func (f *FastCDSSolver) getAvailableNodes(S, D map[int]struct{}) map[int]struct{} {
	return setDifference(f.graph.nodes, setUnion(S, D))
}

func (f *FastCDSSolver) getCandidates(S, A map[int]struct{}) []int {
	var candidates []int
	for v := range A {
		for s := range S {
			if f.graph.HasEdge(v, s) {
				candidates = append(candidates, v)
				break
			}
		}
	}
	return candidates
}

func (f *FastCDSSolver) findPromiseNode(candidates []int, S, A, freeNodes map[int]struct{}) int {
	for _, v := range candidates {
		dominatedByV := f.getDominatedFreeNodes(v, freeNodes)
		for fn := range dominatedByV {
			dominators := f.getPotentialDominators(fn, S, A)
			if len(dominators) == 1 && setContains(dominators, v) {
				return v
			}
		}
	}
	return -1
}

func (f *FastCDSSolver) getPotentialDominators(fn int, S, A map[int]struct{}) map[int]struct{} {
	dominators := make(map[int]struct{})
	candidates := setUnion(S, A)
	for v := range candidates {
		if v == fn || f.graph.HasEdge(v, fn) {
			dominators[v] = struct{}{}
		}
	}
	return dominators
}

func (f *FastCDSSolver) getDominatedFreeNodes(v int, freeNodes map[int]struct{}) map[int]struct{} {
	result := make(map[int]struct{})
	neighbors := f.graph.Neighbors(v)
	for fn := range freeNodes {
		if setContains(neighbors, fn) {
			result[fn] = struct{}{}
		}
	}
	return result
}

func (f *FastCDSSolver) findDominatedCandidate(candidates []int, freeNodes map[int]struct{}) int {
	n := len(candidates)
	if n < 2 {
		return -1
	}
	for i := 0; i < n; i++ {
		v := candidates[i]
		NvF := f.getDominatedFreeNodes(v, freeNodes)
		for j := 0; j < n; j++ {
			if i == j {
				continue
			}
			w := candidates[j]
			NwF := f.getDominatedFreeNodes(w, freeNodes)
			if setIsSubset(NvF, NwF) && !setEqual(NvF, NwF) {
				return v
			}
		}
	}
	return -1
}

func (f *FastCDSSolver) findUselessNode(A, freeNodes map[int]struct{}) int {
	for v := range A {
		if len(f.getDominatedFreeNodes(v, freeNodes)) == 0 {
			return v
		}
	}
	return -1
}

func (f *FastCDSSolver) computeU(w, v int, A map[int]struct{}) map[int]struct{} {
	NwA := setIntersection(f.graph.Neighbors(w), A)
	closedNv := f.graph.ClosedNeighborhood(v)
	return setDifference(NwA, closedNv)
}

func stateKey(S, D map[int]struct{}) string {
	return sliceToString(setToSliceSorted(S)) + "|" + sliceToString(setToSliceSorted(D))
}

func setToSliceSorted(set map[int]struct{}) []int {
	r := setToSlice(set)
	sort.Ints(r)
	return r
}

func sliceToString(slice []int) string {
	if len(slice) == 0 {
		return ""
	}
	s := ""
	for i, v := range slice {
		if i > 0 {
			s += ","
		}
		s += string(rune(v + '0'))
	}
	return s
}
