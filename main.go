package main

import (
	"time"
)

func main() {
	start := time.Now()
	LogEvent([]string{"vobshem", "start", start.String()})
	Scanner("Odin")
	LogEvent([]string{"vobshem", "konec", time.Now().String(), time.Since(start).String()})
}
