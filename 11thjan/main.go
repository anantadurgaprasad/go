package main

import (
	kindergarten "11thjan/kinder_garden"
	"fmt"
)

func main() {
	diagram := "RC\nGG"
	children := []string{"Alice", "Bob", "Charlie"}
	gard, _ := kindergarten.NewGarden(diagram, children)
	fmt.Println(gard.Plants("Alice"))
}
