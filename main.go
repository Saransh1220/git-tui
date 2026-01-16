package main

import (
	"fmt"
)

func main() {
	statuses, _ := GetStatus()

	for _, status := range statuses {
		fmt.Println(status.Name, status.Status)
	}

}
