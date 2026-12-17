package splaytree_test

import (
    "cmp"
    "fmt"
    "slices"

    "github.com/flxch/container/splaytree"
)


type Task struct {
    ID       int
    Priority int
    Title    string
}

func ExampleTree() {

    // Order tasks by Priority, breaking ties by ID.
    tree := splaytree.New(func(a, b Task) bool {
        if a.Priority != b.Priority {
            return cmp.Less(a.Priority, b.Priority)
        }
        return cmp.Less(a.ID, b.ID)
    })

    tree.Add(Task{ID: 1, Priority: 2, Title: "Write docs"})
    tree.Add(Task{ID: 2, Priority: 1, Title: "Fix crash"})
    tree.Add(Task{ID: 3, Priority: 3, Title: "Refactor"})

    if task, ok := tree.Lookup(Task{ID: 2, Priority: 1}); ok {
        fmt.Println("task with priority 1:", task.Title)
    }

    // Remove task with second hightest priority.
    tree.Remove(Task{ID: 1, Priority: 2})

    fmt.Println("remaining tasks:", tree.Slice())

    // Output:
    // task with priority 1: Fix crash
    // remaining tasks: [{2 1 Fix crash} {3 3 Refactor}]
}


func ExampleTree_iterators() {
    tree := splaytree.New(cmp.Less[int])
    for _, v := range []int{40, 10, 30, 20, 50} {
        tree.Add(v)
    }

    fmt.Print("tree elements (ordered ascendingly): ")
    c := 0
    for v := range tree.Ascend() {
        if c > 0 {
            fmt.Print(" ")
        }
        c++
        fmt.Print(v)
    }
    fmt.Println()

    fmt.Print("tree elements (ordered descendingly): ")
    c = 0
    for v := range tree.Descend() {
        if c > 0 {
            fmt.Print(" ")
        }
        c++
        fmt.Print(v)
    }
    fmt.Println()

    // Works with standard library helpers such as slices.Collect:
    coll := slices.Collect(tree.Ascend())
    fmt.Println("colleced tree elements (ascendingly):", coll)

    // Output:
    // tree elements (ordered ascendingly): 10 20 30 40 50
    // tree elements (ordered descendingly): 50 40 30 20 10
    // colleced tree elements (ascendingly): [10 20 30 40 50]
}
