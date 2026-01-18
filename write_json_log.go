package main

import (
	"encoding/json"
	"fmt"
	"os"
)

var cacheLog = [][]string{}

func AddRow(row []string) {
	cacheLog = append(cacheLog, row)
}

func Snapshot() {
	jsonData, err := json.Marshal(cacheLog)
	if err != nil {
		fmt.Println("Error marshalling to JSON:", err)
		return
	}

	reportToFile(jsonData)
}

func reportToFile(data []byte) {
	file, err := os.Create("data.json")
	if err != nil {
		fmt.Println("Error creating file:", err)
		return
	}
	defer file.Close()

	_, err = file.Write(data)
	if err != nil {
		fmt.Println("Error writing JSON to file:", err)
		return
	}

	fmt.Println("JSON written to data.json successfully.")
}
