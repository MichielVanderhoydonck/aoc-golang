package main

import (
	"fmt"
	"os"
	"bufio"
	"strings"
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

func findOptimalSteps(line string) int {
	// Start with one char and grow pattern per successful check
    for candidateLength := 1; candidateLength <= len(line); candidateLength++ {
		pattern := make([]byte, candidateLength)
        valid := true

		// Compare character matches per line of pattern	
        for i := 0; i < len(line); i++ {
            current := line[i]

            // Unknown input characters provide no constraint.
            if current == '?' {
                continue
            }

            position := i % candidateLength

            // First known character establishes this pattern position.
            if pattern[position] == 0 {
                pattern[position] = current
                continue
            }

            // Subsequent known characters must agree.
            if pattern[position] != current {
                valid = false
                break
            }
        }

        if valid {
            return candidateLength
        }
    }

    return len(line)
}

func part1() int {
	total := 0
	fileHandle, err := os.Open("input.txt")
	scanner := bufio.NewScanner(fileHandle)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not read input: %v\n", err)
		return 0
	}
	defer fileHandle.Close()

	for scanner.Scan() {
		line := scanner.Text()
		total += findOptimalSteps(line)
	}

	if err := scanner.Err(); err != nil {
		return 0
	}
	
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		return 0
	}

	return total
}

func part2() int {
    fileHandle, err := os.Open("input.txt")
    if err != nil {
        fmt.Fprintf(os.Stderr, "Could not read input: %v\n", err)
        return 0
    }
    defer fileHandle.Close()

    scanner := bufio.NewScanner(fileHandle)
    var barcode strings.Builder

    for scanner.Scan() {
        barcode.WriteString(scanner.Text())
    }

    if err := scanner.Err(); err != nil {
        fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
        return 0
    }

    return findOptimalSteps(barcode.String())
}
