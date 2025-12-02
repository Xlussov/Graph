package main

import (
	"fmt"

	"github.com/Xlussov/Graph/graph"
)

func main() {
	//? Undirected graph (task 14)
	undirected := graph.New(6, false)
	undirected.AddEdge(0, 1)
	undirected.AddEdge(0, 2)
	undirected.AddEdge(1, 3)
	undirected.AddEdge(2, 4)
	undirected.AddEdge(3, 4)
	undirected.AddEdge(4, 5)

	fmt.Println("DFS:", undirected.DFS(0))
	fmt.Println("BFS:", undirected.BFS(0))

	//? Directed graph (task 14)
	directed := graph.New(5, true)
	directed.AddEdge(1, 0)
	directed.AddEdge(0, 1)
	directed.AddEdge(2, 0)
	directed.AddEdge(1, 3)
	directed.AddEdge(4, 3)
	directed.AddEdge(4, 4)

	fmt.Println("DFS:", directed.DFS(0))
	fmt.Println("BFS:", directed.BFS(0))
}
