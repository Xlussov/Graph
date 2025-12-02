package graph

import (
	"reflect"
	"testing"
)

func TestNewGraph(t *testing.T) {
	g := New(5, false)

	if g.size != 5 {
		t.Errorf("expected size 5, got %d", g.size)
	}

	if len(g.matrix) != 5 || len(g.matrix[0]) != 5 {
		t.Errorf("matrixacency matrix has wrong size")
	}
}

func TestAddEdgeUndirected(t *testing.T) {
	g := New(3, false)

	err := g.AddEdge(0, 1)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if g.matrix[0][1] != 1 || g.matrix[1][0] != 1 {
		t.Errorf("undirected edge not added correctly")
	}
}

func TestAddEdgeDirected(t *testing.T) {
	g := New(3, true)

	err := g.AddEdge(0, 1)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if g.matrix[0][1] != 1 {
		t.Errorf("directed edge missing")
	}

	if g.matrix[1][0] != 0 {
		t.Errorf("directed graph should not add reverse edge")
	}
}

func TestAddEdgeOutOfRange(t *testing.T) {
	g := New(3, false)

	err := g.AddEdge(0, 5)
	if err == nil {
		t.Errorf("expected error for out-of-range index")
	}
}

func TestBFS(t *testing.T) {
	g := New(3, false)
	g.AddEdge(0, 1)
	g.AddEdge(1, 2)

	order := g.BFS(0)
	expected := []int{0, 1, 2}

	if !reflect.DeepEqual(order, expected) {
		t.Errorf("BFS order = %v, expected %v", order, expected)
	}
}

func TestDFS(t *testing.T) {
	g := New(3, false)
	g.AddEdge(0, 1)
	g.AddEdge(1, 2)

	order := g.DFS(0)
	expected := []int{0, 1, 2}

	if !reflect.DeepEqual(order, expected) {
		t.Errorf("DFS order = %v, expected %v", order, expected)
	}
}

func TestDFSBranching(t *testing.T) {
	g := New(3, false)
	g.AddEdge(0, 1)
	g.AddEdge(0, 2)

	order := g.DFS(0)

	valid1 := []int{0, 1, 2}
	valid2 := []int{0, 2, 1}

	if !reflect.DeepEqual(order, valid1) && !reflect.DeepEqual(order, valid2) {
		t.Errorf("DFS unexpected order: %v", order)
	}
}
