package main

import (
    "bufio"
    "cmp"
    "fmt"
    "os"
    "slices"
	"strconv"
)

type Entry struct {
    Value int
    Count int
}

func main() {
    fileHandle, err := os.Open("input.txt")
    if err != nil {
        fmt.Fprintf(os.Stderr, "Could not read input: %v\n", err)
        return
    }
    defer fileHandle.Close()

    occurrence := make(map[int]int)

    scanner := bufio.NewScanner(fileHandle)
    for scanner.Scan() {
		value, _ := strconv.Atoi(scanner.Text())
        occurrence[value]++
    }

    if err := scanner.Err(); err != nil {
        fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
        return
    }

    entries := make([]Entry, 0, len(occurrence))

    for value, count := range occurrence {
        entries = append(entries, Entry{
            Value: value,
            Count: count,
        })
    }

    fmt.Println("Part 1:", part1(entries))
    fmt.Println("Part 2:", part2(entries))
}

func part1(entries []Entry) int {
    sorted := slices.Clone(entries)

    slices.SortFunc(sorted, func(a, b Entry) int {
        return cmp.Compare(b.Count, a.Count)
    })

    result := 1
    for _, entry := range sorted[:min(3, len(sorted))] {
        result *= entry.Value
    }

    return result
}

func part2(entries []Entry) int {
    sorted := slices.Clone(entries)

    slices.SortFunc(sorted, func(a, b Entry) int {
        return cmp.Compare(a.Count, b.Count)
    })

    result := 1
    for _, entry := range sorted[:min(3, len(sorted))] {
        result *= entry.Value
    }

    return result
}