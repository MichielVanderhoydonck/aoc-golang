package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Button struct {
	Kind string
	A    int64
	B    int64
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not read input: %v\n", err)
		os.Exit(1)
	}

	input := strings.TrimSpace(string(data))

	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

// Parse the available buttons from the input.
func parseInput(input string) []Button {
	fields := strings.Fields(input)
	buttons := make([]Button, 0, len(fields))

	for _, field := range fields {
		field = strings.Trim(field, "[]")

		switch {
		case field == "oct":
			buttons = append(buttons, Button{Kind: "oct"})

		case field == "bksp":
			buttons = append(buttons, Button{Kind: "bksp"})

		case strings.HasPrefix(field, "*"):
			a, _ := strconv.ParseInt(field[1:], 10, 64)
			buttons = append(buttons, Button{Kind: "multiply", A: a})

		case strings.HasPrefix(field, "/"):
			a, _ := strconv.ParseInt(field[1:], 10, 64)
			buttons = append(buttons, Button{Kind: "divide", A: a})

		case strings.Contains(field, "->"):
			parts := strings.Split(field, "->")
			a, _ := strconv.ParseInt(parts[0], 10, 64)
			b, _ := strconv.ParseInt(parts[1], 10, 64)
			buttons = append(buttons, Button{Kind: "replace", A: a, B: b})

		default:
			a, _ := strconv.ParseInt(field, 10, 64)
			buttons = append(buttons, Button{Kind: "append", A: a})
		}
	}

	return buttons
}

func applyButton(value int64, button Button) int64 {
	switch button.Kind {
	case "append":
		if value == 0 {
			return button.A
		}
		return value*10 + button.A

	case "multiply":
		return value * button.A

	case "divide":
		if button.A == 0 {
			panic("division by zero")
		}
		return value / button.A

	case "replace":
		s := strconv.FormatInt(value, 10)
		s = strings.ReplaceAll(
			s,
			strconv.FormatInt(button.A, 10),
			strconv.FormatInt(button.B, 10),
		)

		result, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			panic(fmt.Sprintf("invalid replacement result: %v", err))
		}
		return result

	case "oct":
		octal := strconv.FormatInt(value, 8)
		result, err := strconv.ParseInt(octal, 10, 64)
		if err != nil {
			panic(fmt.Sprintf("invalid octal conversion result: %v", err))
		}
		return result

	case "bksp":
		return value / 10

	default:
		panic(fmt.Sprintf("unknown button kind: %s", button.Kind))
	}
}

func part1(input string) int64 {
	buttons := parseInput(input)
	reachable := map[int64]struct{}{0: {}}
	currentLevel := []int64{0}

	for depth := 0; depth < 3; depth++ {
		nextLevel := make([]int64, 0)
		seen := make(map[int64]struct{})

		for _, value := range currentLevel {
			for _, button := range buttons {
				nextValue := applyButton(value, button)

				reachable[nextValue] = struct{}{}

				if _, exists := seen[nextValue]; !exists {
					seen[nextValue] = struct{}{}
					nextLevel = append(nextLevel, nextValue)
				}
			}
		}

		currentLevel = nextLevel
	}

	var total int64

	for value := range reachable {
		total += value
	}

	return total
}


func part2(input string) int64 {
	buttons := parseInput(input)

	// There are exactly 10,000 possible display values: 0-9999.
	// visited[value] tells us whether we've already explored that value.
	visited := make([]bool, 10000)

	// BFS queue: start at zero.
	queue := []int64{0}
	visited[0] = true

	// Process the queue until no new values can be discovered.
	for head := 0; head < len(queue); head++ {
		// Take the next value waiting to be explored.
		currentValue := queue[head]

		// Try every available button on the current display value.
		for _, button := range buttons {
			nextValue := applyButton(currentValue, button)

			// The display cannot exceed four digits.
			// If an operation exceeds the limit, the button
			// effectively does nothing.
			if nextValue > 9999 {
				nextValue = currentValue
			}

			// Convert the resulting value into an array index.
			index := int(nextValue)

			// Skip values we've already discovered.
			// This prevents cycles and guarantees termination.
			if visited[index] {
				continue
			}

			// Mark the value as discovered.
			visited[index] = true

			// Add it to the queue so we can explore its
			// possible transformations later.
			queue = append(queue, nextValue)
		}
	}

	// Sum every distinct reachable value.
	var total int64

	for value, isVisited := range visited {
		if isVisited {
			total += int64(value)
		}
	}

	return total
}

