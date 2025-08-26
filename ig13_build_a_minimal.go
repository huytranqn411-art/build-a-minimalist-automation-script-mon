package main

import (
	"fmt"
	"time"
)

type AutomationScript struct {
	Name        string
	LastRun     time.Time
	Status      string
 ErrorMessage string
}

var scripts = []AutomationScript{
	{"Script1", time.Now(), "Success", ""},
	{"Script2", time.Now().Add(-1 * time.Hour), "Failed", "Error: timeout"},
	{"Script3", time.Now().Add(-2 * time.Hour), "Success", ""},
}

func main() {
	for {
		fmt.Println("Automation Script Monitor")
		fmt.Println("------------------------")
		for _, script := range scripts {
			fmt.Printf("[%s] - Last Run: %v - Status: %s\n", script.Name, script.LastRun, script.Status)
			if script.Status == "Failed" {
				fmt.Printf("  Error: %s\n", script.ErrorMessage)
			}
		}
		fmt.Println()
		time.Sleep(5 * time.Second)
	}
}