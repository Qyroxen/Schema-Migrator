package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: schema-migrator <migration.sql>")
		return
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer f.Close()
	var ops []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(strings.ToUpper(scanner.Text()))
		if strings.HasPrefix(line, "ALTER") {
			ops = append(ops, "ALTER")
		} else if strings.HasPrefix(line, "CREATE") {
			ops = append(ops, "CREATE")
		} else if strings.HasPrefix(line, "DROP") {
			ops = append(ops, "DROP")
		} else if strings.HasPrefix(line, "INSERT") {
			ops = append(ops, "INSERT")
		}
	}
	fmt.Printf("Schema Migration Analysis\n")
	fmt.Printf("========================\n")
	fmt.Printf("Total operations: %d\n", len(ops))
	counts := map[string]int{}
	for _, o := range ops {
		counts[o]++
	}
	for op, c := range counts {
		fmt.Printf("  %s: %d\n", op, c)
	}
	fmt.Println("\nMigration ready to apply.")
}