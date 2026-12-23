// A small grade report using a slice, a loop, and input validation.
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	name := flag.String("name", "Student", "name printed in the report")
	flag.Parse()
	if flag.NArg() == 0 || strings.TrimSpace(*name) == "" {
		fmt.Fprintln(os.Stderr, "Usage: gradebook [-name Anna] 5 4 3 5 (grades: 1..5)")
		os.Exit(1)
	}
	grades := make([]int, 0, flag.NArg())
	for _, text := range flag.Args() {
		grade, err := strconv.Atoi(text)
		if err != nil || grade < 1 || grade > 5 {
			fmt.Fprintf(os.Stderr, "Invalid grade %q: expected an integer from 1 to 5.\n", text)
			os.Exit(1)
		}
		grades = append(grades, grade)
	}
	sum, lowest, highest, passed := 0, grades[0], grades[0], 0
	var counts [6]int
	for _, grade := range grades {
		sum += grade
		counts[grade]++
		if grade < lowest {
			lowest = grade
		}
		if grade > highest {
			highest = grade
		}
		if grade >= 3 {
			passed++
		}
	}
	fmt.Printf("Student: %s\nGrades: %d\nAverage: %.2f\n", *name, len(grades), float64(sum)/float64(len(grades)))
	fmt.Printf("Lowest: %d\nHighest: %d\nPassing grades (3..5): %d/%d\n", lowest, highest, passed, len(grades))
	for grade := 1; grade <= 5; grade++ {
		fmt.Printf("%d: %s (%d)\n", grade, strings.Repeat("*", counts[grade]), counts[grade])
	}
}
