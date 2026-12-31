package main

import (
	"fmt"
	"os"

	"github.com/Cl0v1s/specs/pkg"
)

func main() {
	if len(os.Args) < 2 {
		panic(fmt.Errorf("usage: cmd <path-to-bpmn-file.pl>"))
	}

	fileContent, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}

	xml, err := pkg.Generate(string(fileContent))
	if err != nil {
		panic(err)
	}

	fmt.Println(xml)
}
