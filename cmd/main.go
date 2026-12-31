package main

import (
	"fmt"
	"os"

	"github.com/Cl0v1s/specs/pkg"
)

func main() {
	if len(os.Args) < 3 {
		panic(fmt.Errorf("usage: cmd <command> <path-to-bpmn-file.pl>"))
	}

	cmd := os.Args[1]
	fileContent, err := os.ReadFile(os.Args[2])
	if err != nil {
		panic(err)
	}

	if cmd == "generate" {
		xml, err := pkg.Generate(string(fileContent))
		if err != nil {
			panic(err)
		}

		fmt.Println(xml)
	} else if cmd == "rules" {
		xml, err := pkg.BusinessRules(string(fileContent))
		if err != nil {
			panic(err)
		}
		fmt.Println(*xml)
	}

}
