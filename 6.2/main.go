package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

type Point struct {
	x int
	y int
}

func (this Point) Scale(scalar int) Point {
	return Point{
		x: this.x * scalar,
		y: this.y * scalar,
	}
}

func (this Point) Add(p Point) Point {
	return Point{
		x: this.x + p.x,
		y: this.y + p.y,
	}
}

func (this Point) Sub(p Point) Point {
	return Point{
		x: this.x - p.x,
		y: this.y - p.y,
	}
}

type Node struct {
	id     int
	height int
	sides  []*Node

	hasPos bool
	pos    Point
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

func nodePairKey(a *Node, b *Node) [2]int {
	if b.id > a.id {
		return [2]int{a.id, b.id}
	}

	return [2]int{b.id, a.id}
}

// organize sides and corners around a center node
func organizeSides(center *Node) (outerCornerFromSides map[*Node]map[*Node]*Node, opposedSides map[*Node]*Node, outerCorners []*Node) {
	cornerList := []*Node{}
	corners := map[*Node]map[*Node]*Node{}
	opposed := map[*Node]*Node{}
	// combine sides to find opposites and shared corners
	for _, side1 := range center.sides {
		for _, side2 := range center.sides {
			// same side or combination already tried
			if _, e := corners[side1][side2]; side1 == side2 || e {
				continue
			}

			// quad is made from four points
			var quadCorner *Node = nil

			// check if two sides have a shared corner
			for _, corner1 := range side1.sides {
				for _, corner2 := range side2.sides {
					// found quad corner
					if corner1 != center && corner2 == corner1 {
						quadCorner = corner1
						println("center", center.id, "comm", side1.id, side2.id, "quad corner", quadCorner.id)
						break
					}
				}

				if quadCorner != nil {
					break
				}
			}

			// is adjacent
			if quadCorner != nil {
				if _, e := corners[side1]; !e {
					corners[side1] = map[*Node]*Node{}
				}
				corners[side1][side2] = quadCorner
				if _, e := corners[side2]; !e {
					corners[side2] = map[*Node]*Node{}
				}
				corners[side2][side1] = quadCorner

				cornerList = append(cornerList, quadCorner)
			} else {
				// opposed
				opposed[side1] = side2
				opposed[side2] = side1
			}
		}
	}

	return corners, opposed, cornerList
}

func positionSidesAndCorners(center *Node, corners map[*Node]map[*Node]*Node, opposeds map[*Node]*Node) {
	// position the center sides
	for side, opposed := range opposeds {
		if side.hasPos {
			continue
		}

		// guess the initial positions for the sides of the start node
		// guaranteed opposed corners in a 3x3, the opposed should have a position already
		// since 1 or more quads are guaranteed. Thus, when no opposed is found, it's the start
		if !opposed.hasPos {
			// guess to the right
			opposed.pos = Point{
				x: center.pos.x + 1,
				y: center.pos.y,
			}
			opposed.hasPos = true

			// also add to adjacent
			var adj *Node
			// only one side
			for a, _ := range corners[opposed] {
				adj = a
				break
			}

			// guess up, transversal to the guessed before so we dont accidently set adjacent points of a quad to be colinear
			adj.pos = Point{
				x: center.pos.x,
				y: center.pos.y + 1,
			}
			adj.hasPos = true

			// println("guessed position for opposeds at start")
			println("center", center.id, "guessed side", opposed.id, "pos", opposed.pos.x, opposed.pos.y)
			println("center", center.id, "guessed side", adj.id, "pos", adj.pos.x, adj.pos.y)
		}

		// compute pos
		side.pos = center.pos.Scale(2).Sub(opposed.pos)
		side.hasPos = true
		println("center", center.id, "side", side.id, "pos", side.pos.x, side.pos.y)
	}

	// position the corners
	for side1, adjs := range corners {
		for side2, corner := range adjs {
			// checks
			if corner.hasPos {
				continue
			}
			if !side1.hasPos || !side2.hasPos {
				log.Fatal("all sides should have been positioned")
			}

			corner.pos = side1.pos.Add(side2.pos).Sub(center.pos)
			corner.hasPos = true

			println("center", center.id, "corner", corner.id, "pos", corner.pos.x, corner.pos.y)
		}
	}
}

// organize and compute positions of nodes, tesselating the whole matrix positions
func tesselate(center *Node, seen *map[*Node]bool) {
	// println("tesselating", center.id)

	// either seen or edges (<3 sides) were already computed by their neighbors
	if (*seen)[center] || len(center.sides) < 4 {
		return
	}

	// find which sides of the center node are opposite or adjacent, forming cornersFromSides
	cornersFromSides, opposeds, cornerList := organizeSides(center)

	// compute position of all sides and corners based on center node and already computed sides (or default on first recurse)
	positionSidesAndCorners(center, cornersFromSides, opposeds)

	// recurse on all corners
	(*seen)[center] = true
	for _, c := range cornerList {
		tesselate(c, seen)
	}
}

func getHomogenous(points []Point) [][]float64 {
	pm := make([][]float64, 3) // 3 cause x, y point + unity 1 at the end
	for i := 0; i < 3; i++ {
		pm[i] = make([]float64, len(points))
		for j := 0; j < len(points); j++ {
			if i == 0 {
				pm[i][j] = float64(points[j].x)
			} else if i == 1 {
				pm[i][j] = float64(points[j].y)
			} else {
				pm[i][j] = 1
			}
		}
	}
	return pm
}

func scaleMatrix(a [][]float64, scalar float64) [][]float64 {
	res := make([][]float64, len(a))
	for i := 0; i < len(a); i++ {
		arow := a[i]
		res[i] = make([]float64, len(arow))
		for j := 0; j < len(arow); j++ {
			res[i][j] = a[i][j] * scalar
		}
	}
	return res
}

func mulMatrix(a [][]float64, b [][]float64) [][]float64 {
	res := make([][]float64, len(a))
	for i := 0; i < len(a); i++ {
		arow := a[i]
		brow := b[0]
		res[i] = make([]float64, len(brow))
		for k := 0; k < len(brow); k++ {
			var acc float64 = 0
			for j := 0; j < len(arow); j++ {
				acc += arow[j] * b[j][k]
			}
			res[i][k] = acc
		}
	}
	return res
}

// 3x3
func getDeterminant(m [][]float64) float64 {
	a := m[0][0]
	b := m[0][1]
	c := m[0][2]
	d := m[1][0]
	e := m[1][1]
	f := m[1][2]
	g := m[2][0]
	h := m[2][1]
	i := m[2][2]

	return a*(e*i-f*h) - b*(d*i-f*g) + c*(d*h-e*g)
}

// 3x3
func getAdjacent(m [][]float64) [][]float64 {
	a := m[0][0]
	b := m[0][1]
	c := m[0][2]
	d := m[1][0]
	e := m[1][1]
	f := m[1][2]
	g := m[2][0]
	h := m[2][1]
	i := m[2][2]

	return [][]float64{
		[]float64{e*i - f*h, -(b*i - c*h), b*f - c*e},
		[]float64{-(d*i - f*g), a*i - c*g, -(a*f - c*d)},
		[]float64{d*h - e*g, -(a*h - b*g), a*e - b*d},
	}
}

func getInverse(m [][]float64) [][]float64 {
	det := getDeterminant(m)
	adj := getAdjacent(m)
	return scaleMatrix(adj, 1/det)
}

// 3x3
func getTransform(from []Point, to []Point) [][]float64 {
	ph := getHomogenous(from)
	qh := getHomogenous(to)
	return mulMatrix(qh, getInverse(ph))
}

func transformPoint(p Point, transform [][]float64) Point {
	ph := getHomogenous([]Point{p})
	res := mulMatrix(transform, ph)

	return Point{
		x: int(math.Round(res[0][0])),
		y: int(math.Round(res[1][0])),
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
					hasPos: false,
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

	if err := reader.Err(); err != nil {
		log.Fatal(err)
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

	// set center
	l := int(math.Sqrt(float64(len(nodes))))
	center.pos.x = l / 2
	center.pos.y = l / 2
	center.hasPos = true

	// recurse and position all points
	tesselate(center, &map[*Node]bool{})

	// ID 1 11,20
	// ID 2 10,22
	// ID 3 12,20
	// ID 7 12,22
	// H := getTransform(
	// 	[]Point{nodes[1].pos, nodes[2].pos, nodes[3].pos},
	// 	[]Point{
	// 		Point{x: 11, y: 20},
	// 		Point{x: 10, y: 22},
	// 		Point{x: 12, y: 20},
	// 	},
	// )

	H := getTransform(
		[]Point{nodes[1].pos, nodes[2].pos, nodes[3].pos},
		[]Point{
			Point{x: 47, y: 30},
			Point{x: 29, y: 59},
			Point{x: 56, y: 35},
		},
	)

	target := transformPoint(nodes[2026].pos, H)

	println(target.x, target.y)
}
