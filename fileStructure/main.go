package main

import (
	_ "fileStructure/pkg1"
	"fmt"
	"os"
)

const mainName string = "main"

var mainVar string = getMainVar()

func init() {
	fmt.Println("main init method invoked")
}

//TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

func main() {
	fmt.Println(os.Args)
	fmt.Println("main method invoked")
}

func getMainVar() string {
	println("main ... getMainVar ... method invoked")
	return mainName
}
