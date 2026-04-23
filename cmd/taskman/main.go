package main

import (
	"fmt"

	jsonfile "github.com/Drolllted/cli-go/internal/jsonFile"
)

func main() {
	fmt.Println("Hello Worlds")
	jsonfile.SaveFile()
	jsonfile.ReadFile()
}
