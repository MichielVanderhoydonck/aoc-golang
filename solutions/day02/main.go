package main

import (
    "fmt"
    "os"
    "strings"
)

func main() {
	// Lookup here to deduce the target distance
    patternIndex := map[rune]int{
        'r': 0,
        'o': 1,
        'y': 2,
        'g': 3,
        'b': 4,
        'v': 5,
    }

    data, _ := os.ReadFile("input.txt")
    instructions := strings.TrimSpace(string(data))

    fmt.Println("Part 1:", part1(instructions, patternIndex))
	fmt.Println("Part 2:", part2(instructions, patternIndex))
}

// With position being the current index in the pattern, target the current instruction from the input and the cycle lenght of the pattern:
// We calculate the distance to arrive at the target from the position keeping the cycle length into mind.
// When we're at a position that matches the target we take the cycle lenght for distance.
func calculateDistance(position, target, cycleLength int) int {
    distance := (target - position%cycleLength + cycleLength) % cycleLength

    if distance == 0 {
        distance = cycleLength
    }

    return distance
}

func part1(instructions string, pattern map[rune]int) int {
    position := 0
    cycleLength := len(pattern)

    for _, instruction := range instructions {
        target := pattern[instruction]
        position += calculateDistance(position, target, cycleLength)
    }

    return position
}

// For every available instruction:
//   1. Check whether we still have occurrences left.
//   2. Calculate how far the robot would travel.
//   3. Compare it against the best distance found so far.
//   4. Keep the instruction that travels furthest.
func part2(instructions string, pattern map[rune]int) int {
    available := make(map[rune]int)

	// frequency map
    for _, instruction := range instructions {
        available[instruction]++
    }

    position := 0
    cycleLength := len(pattern)

	// countdown finding best available instruction
    for remaining := len(instructions); remaining > 0; remaining-- {
        bestInstruction := rune(0)
        bestDistance := -1

        for instruction, count := range available {
            if count == 0 {
                continue
            }

            distance := calculateDistance(
                position,
                pattern[instruction],
                cycleLength,
            )

            if distance > bestDistance {
                bestDistance = distance
                bestInstruction = instruction
            }
        }

        position += bestDistance
		// decrementing it since frequency changes after using it
        available[bestInstruction]--
    }

    return position
}
