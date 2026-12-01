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
        value, err := strconv.Atoi(scanner.Text())
        if err != nil {
            fmt.Fprintf(os.Stderr, "Invalid input: %v\n", err)
            return
        }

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

    slices.SortFunc(entries, func(a, b Entry) int {
        return cmp.Compare(a.Count, b.Count)
    })

    fmt.Println("Part 1:", part1(entries))
    fmt.Println("Part 2:", part2(entries))
}

func part1(entries []Entry) int {
    result := 1

    for _, entry := range entries[len(entries)-min(3, len(entries)):] {
        result *= entry.Value
    }

    return result
}

func part2(entries []Entry) int {
    result := 1

    for _, entry := range entries[:min(3, len(entries))] {
        result *= entry.Value
    }

    return result
}