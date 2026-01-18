package main

/* type Event interface {
    GetID() string
    GetMethod() string
}

type BaseEvent struct {
    ID     string `json:"id"`
    Method string `json:"method"`
}

type ParseEvent struct {
    BaseEvent
    Duration int64  `json:"duration"`
    Value    string `json:"value"`
}

type FetchEvent struct {
    BaseEvent
    Duration    int64  `json:"duration"`
    ContentType string `json:"contentType"`
}

type StartEndEvent struct {
    BaseEvent
    Time int64 `json:"time"`
} */

import (
	"fmt"
	"strings"
)

func LogEvent(row []string) {
	fmt.Println("=>", strings.Join(row, " "))
	fmt.Println("-----")

	AddRow(row)
	if row[1] == "end" {
		Snapshot()
	}
}

/* func addition(val ...int) int {
    s := 0

    for x := range val {
        s += val[x]
    }

    fmt.Println("Total Sum: ", s)
    return s
} */
