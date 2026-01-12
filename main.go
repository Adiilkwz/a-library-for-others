package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 2 {
		fmt.Fprintln(os.Stderr, "Usage: go run . <filename>.csv")
		os.Exit(1)
	}

	filename := os.Args[1]

	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	var csvparser CSVParser = &MyCSVParser{}

	linesReadCount := 0
	var dataReady bool

	for {
		fmt.Print("\n")
		fmt.Println("CSV file parser")
		fmt.Println("1. Read next line")
		fmt.Println("2. Get number of fields")
		fmt.Println("3. Get specific field")
		fmt.Println("4. Exit")
		fmt.Print("Choose an option: ")

		var choice int
		fmt.Scan(&choice)

		switch choice {
		case 1:
			line, err := csvparser.ReadLine(file)
			if err != nil {
				if err == io.EOF {
					fmt.Println("There is no more lines in file.")
					continue
				}
				fmt.Println("Error reading line:", err)
				continue
			}

			linesReadCount++
			dataReady = true
			fmt.Println("Is data ready to work?", dataReady)
			fmt.Printf("Current line %d: %s\n", linesReadCount, line)
		case 2:
			if !dataReady {
				fmt.Println("Error: Lines hadn't read yet. Select option 1 first.")
				continue
			}

			totalFields := csvparser.GetNumberOfFields()
			fmt.Printf("Number of fields on line %d: %d\n", linesReadCount, totalFields)
		case 3:
			if !dataReady {
				fmt.Println("Error: Lines hadn't read yet. Select option 1 first.")
				continue
			}

			var number int
			fmt.Print("Write the field number: ")
			fmt.Scan(&number)

			field, err := csvparser.GetField(number)
			if err != nil {
				fmt.Printf("Error: %s\n", err)
			} else {
				fmt.Printf("Field %d on line %d: %s\n", number, linesReadCount, field)
			}
		case 4:
			fmt.Println("\nGoodbye")
			os.Exit(0)
		}
	}
}
