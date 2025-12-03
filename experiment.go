package main

import (
	"fmt"
	"time"
)

type ExperimentResult struct {
	Description   string
	GraphSize     int
	EdgeCount     int
	BFSize        int
	BFTime        time.Duration
	EffSize       int
	EffTime       time.Duration
	SolutionMatch bool
	BFSkipped     bool
}

func RunExperiment(desc string, g *Graph, skipBF bool) ExperimentResult {
	result := ExperimentResult{
		Description: desc,
		GraphSize:   g.NodeCount(),
		EdgeCount:   g.EdgeCount(),
		BFSkipped:   skipBF,
	}

	// Brute Force
	if !skipBF {
		bfSolver := NewBruteForceSolver(g.Copy())
		start := time.Now()
		sol := bfSolver.FindCDS()
		result.BFTime = time.Since(start)
		if sol != nil {
			result.BFSize = len(sol)
		} else {
			result.BFSize = -1
		}
	} else {
		result.BFSize = -2
	}

	// Fast CDS
	effSolver := NewFastCDSSolver(g.Copy())
	start := time.Now()
	sol := effSolver.FindCDS()
	result.EffTime = time.Since(start)
	if sol != nil {
		result.EffSize = len(sol)
	} else {
		result.EffSize = -1
	}

	if result.BFSize >= 0 && result.EffSize >= 0 {
		result.SolutionMatch = (result.BFSize == result.EffSize)
	} else {
		result.SolutionMatch = (result.BFSize == result.EffSize)
	}
	return result
}

func PrintResult(r ExperimentResult) {
	bfStr := "N/A"
	if r.BFSkipped { bfStr = "SKIP" } else if r.BFSize >= 0 { bfStr = fmt.Sprintf("%d", r.BFSize) }
	
	effStr := "N/A"
	if r.EffSize >= 0 { effStr = fmt.Sprintf("%d", r.EffSize) }

	bfTime := "—"
	if !r.BFSkipped { bfTime = fmt.Sprintf("%.4f", r.BFTime.Seconds()) }

	match := "—"
	if !r.BFSkipped && r.BFSize >= 0 {
		if r.SolutionMatch { match = "✓" } else { match = "✗" }
	}

	fmt.Printf("%-25s | %4d nodes | %5d edges | BF: %4s (%8ss) | Eff: %4s (%8.4fs) | %s\n",
		r.Description, r.GraphSize, r.EdgeCount, bfStr, bfTime, effStr, r.EffTime.Seconds(), match)
}

func PrintHeader() {
	fmt.Println("==================================================================================================")
	fmt.Printf("%-25s | %10s | %11s | %18s | %20s | %5s\n",
		"Description", "Nodes", "Edges", "BruteForce", "Effective", "Match")
	fmt.Println("==================================================================================================")
}
