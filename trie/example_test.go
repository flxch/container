package trie_test

import (
	"fmt"
	"sort"

	"github.com/flxch/container/trie"
)

func ExampleTrie() {
	words := trie.New[byte, string]()
	words.Put([]byte("car"), "vehicle")
	words.Put([]byte("cat"), "animal")

	value, ok := words.Get([]byte("car"))
	fmt.Println(value, ok)

	// Output:
	// vehicle true
}

func ExampleTrie_WalkPrefix() {
	words := trie.New[byte, string]()
	words.Put([]byte("car"), "vehicle")
	words.Put([]byte("cart"), "trolley")
	words.Put([]byte("cat"), "animal")

	var matches []string
	words.WalkPrefix([]byte("ca"), func(key []byte, value string) bool {
		matches = append(matches, fmt.Sprintf("%s: %s", key, value))
		return true
	})
	sort.Strings(matches)
	for _, match := range matches {
		fmt.Println(match)
	}

	// Output:
	// car: vehicle
	// cart: trolley
	// cat: animal
}

func ExampleTrie_LongestPrefix() {
	routes := trie.New[byte, string]()
	routes.Put([]byte("/"), "root")
	routes.Put([]byte("/api/"), "api")
	routes.Put([]byte("/admin/"), "admin")

	handler, length, ok := routes.LongestPrefix([]byte("/api/users"))
	fmt.Println(handler, length, ok)

	// Output:
	// api 5 true
}

func ExampleTrie_DeletePrefix() {
	words := trie.New[byte, int]()
	words.Put([]byte("car"), 1)
	words.Put([]byte("cart"), 2)
	words.Put([]byte("cat"), 3)
	words.Put([]byte("dog"), 4)

	fmt.Println(words.DeletePrefix([]byte("car")))
	fmt.Println(words.Len())

	// Output:
	// 2
	// 2
}
