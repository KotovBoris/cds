package main

func main() {
	tests := []struct {
		genFunc func() *Graph
		desc    string
		skipBF  bool
	}{
		// Циклы
		// {func() *Graph { return CycleGraph(5) }, "Cycle_5", false},
		// {func() *Graph { return CycleGraph(6) }, "Cycle_6", false},
		// {func() *Graph { return CycleGraph(7) }, "Cycle_7", false},
		// {func() *Graph { return CycleGraph(8) }, "Cycle_8", false},
		// {func() *Graph { return CycleGraph(9) }, "Cycle_9", false},
		// {func() *Graph { return CycleGraph(10) }, "Cycle_10", false},
		// {func() *Graph { return CycleGraph(12) }, "Cycle_12", false},
		// {func() *Graph { return CycleGraph(15) }, "Cycle_15", false},
		// {func() *Graph { return CycleGraph(17) }, "Cycle_17", false},
		// {func() *Graph { return CycleGraph(20) }, "Cycle_20", false},
		// {func() *Graph { return CycleGraph(21) }, "Cycle_21", false},
		// {func() *Graph { return CycleGraph(22) }, "Cycle_22", false},
		// {func() *Graph { return CycleGraph(23) }, "Cycle_23", false},
		// {func() *Graph { return CycleGraph(24) }, "Cycle_24", false},

		// // Пути
		// {func() *Graph { return PathGraph(5) }, "Path_5", false},
		// {func() *Graph { return PathGraph(6) }, "Path_6", false},
		// {func() *Graph { return PathGraph(7) }, "Path_7", false},
		// {func() *Graph { return PathGraph(8) }, "Path_8", false},
		// {func() *Graph { return PathGraph(9) }, "Path_9", false},
		// {func() *Graph { return PathGraph(10) }, "Path_10", false},
		// {func() *Graph { return PathGraph(12) }, "Path_12", false},
		// {func() *Graph { return PathGraph(15) }, "Path_15", false},
		// {func() *Graph { return PathGraph(17) }, "Path_17", false},
		// {func() *Graph { return PathGraph(20) }, "Path_20", false},
		// {func() *Graph { return PathGraph(21) }, "Path_21", false},
		// {func() *Graph { return PathGraph(22) }, "Path_22", false},
		// {func() *Graph { return PathGraph(23) }, "Path_23", false},
		// {func() *Graph { return PathGraph(24) }, "Path_24", false},

		// // Решётки
		// {func() *Graph { return GridGraph(3, 3) }, "Grid_3x3", false},
		// {func() *Graph { return GridGraph(3, 4) }, "Grid_3x4", false},
		// {func() *Graph { return GridGraph(3, 5) }, "Grid_3x5", false},
		// {func() *Graph { return GridGraph(3, 6) }, "Grid_3x6", false},
		// {func() *Graph { return GridGraph(4, 4) }, "Grid_4x4", false},
		// {func() *Graph { return GridGraph(4, 5) }, "Grid_4x5", false},
		// {func() *Graph { return GridGraph(4, 6) }, "Grid_4x6", false},
		// {func() *Graph { return GridGraph(5, 5) }, "Grid_5x5", false},

		// Звёзды
		{func() *Graph { return StarGraph(5) }, "Star_5", false},
		{func() *Graph { return StarGraph(10) }, "Star_10", false},
		{func() *Graph { return StarGraph(15) }, "Star_15", false},
		{func() *Graph { return StarGraph(20) }, "Star_20", false},
		{func() *Graph { return StarGraph(25) }, "Star_25", false},
		{func() *Graph { return StarGraph(30) }, "Star_30", false},

		// Полные графы
		{func() *Graph { return CompleteGraph(5) }, "Complete_5", false},
		{func() *Graph { return CompleteGraph(6) }, "Complete_6", false},
		{func() *Graph { return CompleteGraph(7) }, "Complete_7", false},
		{func() *Graph { return CompleteGraph(8) }, "Complete_8", false},
		{func() *Graph { return CompleteGraph(9) }, "Complete_9", false},
		{func() *Graph { return CompleteGraph(10) }, "Complete_10", false},
		{func() *Graph { return CompleteGraph(12) }, "Complete_12", false},
		{func() *Graph { return CompleteGraph(15) }, "Complete_15", false},

		// ER с p=0.2
		{func() *Graph { return ErdosRenyiGraph(10, 0.2, 43) }, "ER(10,0.2)", false},
		{func() *Graph { return ErdosRenyiGraph(15, 0.2, 43) }, "ER(15,0.2)", false},
		{func() *Graph { return ErdosRenyiGraph(20, 0.2, 43) }, "ER(20,0.2)", false},
		{func() *Graph { return ErdosRenyiGraph(24, 0.2, 43) }, "ER(24,0.2)", false},

		// ER с p=0.3
		{func() *Graph { return ErdosRenyiGraph(5, 0.3, 43) }, "ER(5,0.3)", false},
		{func() *Graph { return ErdosRenyiGraph(6, 0.3, 43) }, "ER(6,0.3)", false},
		{func() *Graph { return ErdosRenyiGraph(7, 0.3, 43) }, "ER(7,0.3)", false},
		{func() *Graph { return ErdosRenyiGraph(8, 0.3, 43) }, "ER(8,0.3)", false},
		{func() *Graph { return ErdosRenyiGraph(9, 0.3, 43) }, "ER(9,0.3)", false},
		{func() *Graph { return ErdosRenyiGraph(10, 0.3, 43) }, "ER(10,0.3)", false},
		{func() *Graph { return ErdosRenyiGraph(12, 0.3, 43) }, "ER(12,0.3)", false},
		{func() *Graph { return ErdosRenyiGraph(15, 0.3, 43) }, "ER(15,0.3)", false},
		{func() *Graph { return ErdosRenyiGraph(17, 0.3, 43) }, "ER(17,0.3)", false},
		{func() *Graph { return ErdosRenyiGraph(20, 0.3, 43) }, "ER(20,0.3)", false},
		{func() *Graph { return ErdosRenyiGraph(21, 0.3, 43) }, "ER(21,0.3)", false},
		{func() *Graph { return ErdosRenyiGraph(22, 0.3, 43) }, "ER(22,0.3)", false},
		{func() *Graph { return ErdosRenyiGraph(23, 0.3, 43) }, "ER(23,0.3)", false},
		{func() *Graph { return ErdosRenyiGraph(24, 0.3, 43) }, "ER(24,0.3)", false},

		// ER с p=0.5
		{func() *Graph { return ErdosRenyiGraph(10, 0.5, 43) }, "ER(10,0.5)", false},
		{func() *Graph { return ErdosRenyiGraph(15, 0.5, 43) }, "ER(15,0.5)", false},
		{func() *Graph { return ErdosRenyiGraph(20, 0.5, 43) }, "ER(20,0.5)", false},
		{func() *Graph { return ErdosRenyiGraph(24, 0.5, 43) }, "ER(24,0.5)", false},

		// ER с p=0.7
		{func() *Graph { return ErdosRenyiGraph(10, 0.7, 43) }, "ER(10,0.7)", false},
		{func() *Graph { return ErdosRenyiGraph(15, 0.7, 43) }, "ER(15,0.7)", false},
		{func() *Graph { return ErdosRenyiGraph(20, 0.7, 43) }, "ER(20,0.7)", false},

		// Деревья
		{func() *Graph { return RandomTree(5, 42) }, "Tree_5", false},
		{func() *Graph { return RandomTree(6, 42) }, "Tree_6", false},
		{func() *Graph { return RandomTree(7, 42) }, "Tree_7", false},
		{func() *Graph { return RandomTree(8, 42) }, "Tree_8", false},
		{func() *Graph { return RandomTree(9, 42) }, "Tree_9", false},
		{func() *Graph { return RandomTree(10, 42) }, "Tree_10", false},
		{func() *Graph { return RandomTree(12, 42) }, "Tree_12", false},
		{func() *Graph { return RandomTree(15, 42) }, "Tree_15", false},
		{func() *Graph { return RandomTree(17, 42) }, "Tree_17", false},
		{func() *Graph { return RandomTree(20, 42) }, "Tree_20", false},
		{func() *Graph { return RandomTree(21, 42) }, "Tree_21", false},
		{func() *Graph { return RandomTree(22, 42) }, "Tree_22", false},
		{func() *Graph { return RandomTree(23, 42) }, "Tree_23", false},
		{func() *Graph { return RandomTree(24, 42) }, "Tree_24", false},
	}

	PrintHeader()

	for _, test := range tests {
		g := test.genFunc()
		result := RunExperiment(test.desc, g, test.skipBF)
		PrintResult(result)
	}
}
