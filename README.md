# Graph Package in Go

This repository provides a **simple graph implementation in Go** with support for **directed and undirected graphs**, **adjacency matrix representation**, and **graph traversal algorithms** like **BFS** and **DFS**.

---

## 📘 Features

* Create **directed** or **undirected** graphs.
* Represent graphs as an **adjacency matrix**.
* Add edges safely with **bounds checking**.
* Traverse graphs using:

  * **Breadth-First Search (BFS)**
  * **Depth-First Search (DFS)**

---

## 🧠 How It Works

The `Graph` struct stores the size, type (directed/undirected), and the adjacency matrix:

```go
g := graph.New(5, false) // 5 vertices, undirected
```

You can add edges using `AddEdge`:

```go
g.AddEdge(0, 1) // adds edge 0→1 (and 1→0 if undirected)
```

Traverse the graph using BFS or DFS:

```go
order := g.BFS(0) // starting from vertex 0
order := g.DFS(0)
```

The adjacency matrix can be printed with:

```go
g.Print()
```

---

## 🚀 Run Example

```bash
go run ./cmd/main.go
```

Example output for an undirected graph:

```text
DFS: [0 1 3 4 5 2]
BFS: [0 1 2 3 4 5]
```

---

## 🧪 Run Tests

```bash
go test ./...
```

The package includes tests for:

* Graph creation (`New`)
* Adding edges (directed and undirected)
* Edge bounds checking
* BFS and DFS traversals
* DFS branching order validation

---

## 🧩 Examples

### 1. Undirected Graph

```go
undirected := graph.New(6, false)
undirected.AddEdge(0, 1)
undirected.AddEdge(0, 2)
undirected.AddEdge(1, 3)
undirected.AddEdge(2, 4)
undirected.AddEdge(3, 4)
undirected.AddEdge(4, 5)

fmt.Println("DFS:", undirected.DFS(0))
fmt.Println("BFS:", undirected.BFS(0))
```

### 2. Directed Graph

```go
directed := graph.New(5, true)
directed.AddEdge(1, 0)
directed.AddEdge(0, 1)
directed.AddEdge(2, 0)
directed.AddEdge(1, 3)
directed.AddEdge(4, 3)
directed.AddEdge(4, 4) // self-loop

fmt.Println("DFS:", directed.DFS(0))
fmt.Println("BFS:", directed.BFS(0))
```

---

## 🔹 Notes

* **BFS** explores vertices level by level, using a queue.
* **DFS** explores as deep as possible along each branch before backtracking, using recursion.
* Works for **any graph size** defined at creation.
* Self-loops are supported in directed graphs.

---

© 2025 Danil Xlussov — minimalistic Go graph library with BFS and DFS support.
