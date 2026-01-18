package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func quoteStrings(entry []string) []string {
	quoted := make([]string, len(entry))
	for i, s := range entry {
		quoted[i] = strconv.Quote(s)
	}

	return quoted
}

func readFile(logFileName string) func() [][]string {
	return func() [][]string {

		file, err := os.OpenFile(logFileName, os.O_RDWR|os.O_CREATE, 0644)
		if err != nil {
			log.Fatal(err)
		}
		defer file.Close()

		reader := csv.NewReader(file)
		entries, err := reader.ReadAll()
		if err != nil {
			log.Fatal(err)
		}

		return entries
	}
}

func writeToFile(logFileName string) func(entry []string) {
	return func(entry []string) {
		quotedEntry := quoteStrings(entry)

		file, err := os.OpenFile(logFileName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			fmt.Println("Error opening file:", err)
			return
		}
		defer file.Close()

		text := strings.Join(quotedEntry, ",") + "\n"
		if _, err := file.WriteString(text); err != nil {
			fmt.Println("Error writing to file:", err)
			return
		}
	}
}

func Logs(logFileName int) (func() [][]string, func(entry []string)) {
	fullLogFileName := strconv.Itoa(logFileName) + ".csv"
	WriteToFile := writeToFile(fullLogFileName)
	ReadFile := readFile(fullLogFileName)

	return ReadFile, WriteToFile
}
