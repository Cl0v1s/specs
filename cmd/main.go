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

	switch cmd {
	case "generate":
		xml, err := pkg.Generate(string(fileContent))
		if err != nil {
			panic(err)
		}
		fmt.Println(xml)
	case "dmn":
		if len(os.Args) < 4 {
			panic(fmt.Errorf("usage: cmd dmn <path-to-bpmn-file.pl> <business_rule>..."))
		}
		xml, err := pkg.GenerateDMN(string(fileContent), os.Args[3:]...)
		if err != nil {
			panic(err)
		}
		fmt.Println(xml)
	case "query":
		if len(os.Args) < 4 {
			panic(fmt.Errorf("usage: cmd query <path-to-bpmn-file.pl> <query>"))
		}
		xml, err := pkg.Query(string(fileContent), os.Args[3])
		if err != nil {
			panic(err)
		}
		fmt.Println(xml)
	}

}
