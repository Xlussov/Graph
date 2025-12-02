package main

import (
	"fmt"

	"github.com/Xlussov/Graph/graph"
)

func main() {
	//? Undirected graph (task 14)
	undirected := graph.New(6, false)
	undirected.AddEdge(0, 1) // a—b
	undirected.AddEdge(0, 2) // a—c
	undirected.AddEdge(1, 3) // b—d
	undirected.AddEdge(2, 4) // c—f
	undirected.AddEdge(3, 4) // d—f
	undirected.AddEdge(4, 5) // f—e

	fmt.Println("DFS:", undirected.DFS(0))
	fmt.Println("BFS:", undirected.BFS(0))

	//? Directed graph (task 14)
	directed := graph.New(5, true)
	directed.AddEdge(1, 0) // b→a
	directed.AddEdge(0, 1) // a→b
	directed.AddEdge(2, 0) // c→a
	directed.AddEdge(1, 3) // b→d
	directed.AddEdge(4, 3) // f→d
	directed.AddEdge(4, 4) // f→f (self-loop)

	fmt.Println("DFS:", directed.DFS(0))
	fmt.Println("BFS:", directed.BFS(0))
}
