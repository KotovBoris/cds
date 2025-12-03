package main

// интерфейс для поиска CDS
type Solver interface {
	FindCDS() []int
}
