package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

type Tree struct {
	X int
	Y int
}

type Square [4]Tree

// rotate90 rotates a 2D vector 90 degrees counterclockwise.
func rotate90(v Tree) Tree {
	return Tree{
		X: -v.Y,
		Y: v.X,
	}
}

func main() {
	fileHandle, err := os.Open("input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not read input: %v\n", err)
		return
	}
	defer fileHandle.Close()

	trees, treeMap, err := parseInput(fileHandle)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		return
	}

	fmt.Println("Part 1:", part1(trees, treeMap))
	fmt.Println("Part 2:", part2(trees, treeMap))
}

// parseInput reads the grid and returns all '#' tree coordinates as a slice and lookup set.
func parseInput(fileHandle *os.File) ([]Tree, map[Tree]struct{}, error) {
	trees := []Tree{}
	treeMap := make(map[Tree]struct{})
	scanner := bufio.NewScanner(fileHandle)
	y := 0
	for scanner.Scan() {
		line := scanner.Text()
		for x, char := range line {
			if char == '#' {
				tree := Tree{X: x, Y: y}
				trees = append(trees, tree)
				treeMap[tree] = struct{}{}
			}
		}
		y++
	}

	if err := scanner.Err(); err != nil {
		return nil, nil, err
	}

	return trees, treeMap, nil
}

// part1 counts axis-aligned squares formed by four trees.
func part1(trees []Tree, treeMap map[Tree]struct{}) int {
	// Find squares
	count := 0

	for _, topLeft := range trees {
		for _, topRight := range trees {

			// Ensure horizontal alignment and correct orientation
			if topRight.Y != topLeft.Y || topRight.X <= topLeft.X {
				continue
			}

			distance := topRight.X - topLeft.X

			bottomLeft := Tree{
				X: topLeft.X,
				Y: topLeft.Y + distance,
			}

			bottomRight := Tree{
				X: topRight.X,
				Y: topLeft.Y + distance,
			}

			_, hasBottomLeft := treeMap[bottomLeft]
			_, hasBottomRight := treeMap[bottomRight]

			if hasBottomLeft && hasBottomRight {
				count++
			}
		}
	}

	return count
}

// part2 counts all squares (including rotated ones) formed by four trees.
func part2(trees []Tree, treeMap map[Tree]struct{}) int {
	squares := make(map[Square]struct{})

	for i, a := range trees {
		for j := i + 1; j < len(trees); j++ {
			b := trees[j]

			// Vector between the two selected corners
			v := Tree{
				X: b.X - a.X,
				Y: b.Y - a.Y,
			}

			// Try both possible 90-degree rotations
			for _, rotation := range []Tree{
				rotate90(v),
				rotate90(Tree{X: -v.X, Y: -v.Y}),
			} {
				c := Tree{
					X: a.X + rotation.X,
					Y: a.Y + rotation.Y,
				}

				d := Tree{
					X: b.X + rotation.X,
					Y: b.Y + rotation.Y,
				}

				_, hasC := treeMap[c]
				_, hasD := treeMap[d]

				if hasC && hasD {
					square := canonicalSquare([4]Tree{a, b, c, d})
					squares[square] = struct{}{}
				}
			}
		}
	}

	return len(squares)
}

// avoid discovering the same square multiple times
func canonicalSquare(corners [4]Tree) Square {
	sort.Slice(corners[:], func(i, j int) bool {
		if corners[i].X == corners[j].X {
			return corners[i].Y < corners[j].Y
		}
		return corners[i].X < corners[j].X
	})

	return Square(corners)
}
