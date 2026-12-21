package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	excelFile := prompt("Excel File: ")
	fmt.Print(excelFile)
}

func prompt(question string) string {
	fmt.Println(question)
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		return scanner.Text()
	}
	if err := scanner.Err(); err != nil {
		os.Exit(1)
	}
	return ""
}
