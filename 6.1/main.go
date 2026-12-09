package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Node struct {
	id     int
	height int
	sides  []*Node
}

func printNode(node *Node) {
	fmt.Printf("%d [%d]: ", node.id, node.height)
	for _, n := range node.sides {
		fmt.Printf("%d, ", n.id)
	}
	fmt.Printf("\n")
}

func mapHeights(node *Node, height int, seen *map[*Node]bool) {
	// ignore seen for this corner run
	_, e := (*seen)[node]
	if e {
		return
	}

	// first time
	if node.height == -1 {
		node.height = height
	} else {
		// keep the lowest
		if height < node.height {
			node.height = height
		} else {
			// end early since derivations from this always keep growing
			return
		}

	}

	// recurse
	for _, n := range node.sides {
		mapHeights(n, height+1, seen)
	}
}

func main() {
	file, ferr := os.OpenFile("./input.txt", os.O_RDONLY, os.ModePerm)
	if ferr != nil {
		log.Fatal(ferr)
	}
	defer file.Close()

	reader := bufio.NewScanner(file)
	seps := "-,"

	nodes := map[int]*Node{}
	corners := map[int]*Node{}

	// for each node
	for reader.Scan() {
		input := reader.Text()

		// split
		valuesStr := strings.FieldsFunc(input, func(r rune) bool {
			return strings.ContainsRune(seps, r)
		})

		var curNodes []*Node

		// get all number and create nodes
		for _, v := range valuesStr {
			n, _ := strconv.Atoi(v)

			node, e := nodes[n]
			if !e {
				node = &Node{
					id:     n,
					height: -1,
				}
				nodes[n] = node
			}

			curNodes = append(curNodes, node)
		}

		// first is parent
		parent := curNodes[0]
		for _, child := range curNodes[1:] {
			// add realations
			parent.sides = append(parent.sides, child)
			child.sides = append(child.sides, parent)

			// corner tracking
			if len(parent.sides) == 2 {
				corners[parent.id] = parent
			} else {
				delete(corners, parent.id)
			}
			if len(child.sides) == 2 {
				corners[child.id] = child
			} else {
				delete(corners, child.id)
			}
		}
	}

	// recurse map heights for each corner
	for _, c := range corners {
		mapHeights(c, 0, &map[*Node]bool{})
		// println("From corner", c.id)
		// for _, n := range nodes {
		// 	printNode(n)
		// }
	}

	// iterate to find biggest (center)
	var center *Node
	for _, n := range nodes {
		if center == nil || n.height > center.height {
			center = n
		}
	}

	println(center.id)
}
