package graph

import (
	"errors"
	"fmt"
)

type Graph struct {
	size     int
	directed bool
	matrix      [][]int
}

func New(size int, directed bool) *Graph {
	matrix := make([][]int, size)
	for i := range matrix {
		matrix[i] = make([]int, size)
	}

	return &Graph{
		size:     size,
		directed: directed,
		matrix:      matrix,
	}
}

func (g *Graph) AddEdge(v1, v2 int) error {
	if v1 < 0 || v2 < 0 || v1 >= g.size || v2 >= g.size {
		return errors.New("vertex index out of range")
	}

	g.matrix[v1][v2] = 1
	if !g.directed {
		g.matrix[v2][v1] = 1
	}

	return nil
}

func (g *Graph) BFS(start int) []int {
	visited := make([]bool, g.size)
	queue := []int{start}
	order := []int{}

	visited[start] = true

	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		order = append(order, v)

		for i := 0; i < g.size; i++ {
			if g.matrix[v][i] == 1 && !visited[i] {
				visited[i] = true
				queue = append(queue, i)
			}
		}
	}

	return order
}

func (g *Graph) DFS(start int) []int {
	visited := make([]bool, g.size)
	order := []int{}

	var dfs func(v int)
	dfs = func(v int) {
		visited[v] = true
		order = append(order, v)

		for i := 0; i < g.size; i++ {
			if g.matrix[v][i] == 1 && !visited[i] {
				dfs(i)
			}
		}
	}

	dfs(start)
	return order
}

func (g *Graph) Print() {
	for _, row := range g.matrix {
		fmt.Println(row)
	}
}
