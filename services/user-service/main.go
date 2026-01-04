package main

import (
	"fmt"

	"github.com/rizqyn9/go-playground/shared"
)

func main() {
	example := shared.NewExample("Hello World!")
	fmt.Println(example.GetName())
}
