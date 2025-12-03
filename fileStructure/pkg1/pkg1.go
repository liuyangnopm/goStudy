package pkg1

import (
	_ "fileStructure/pkg2"
	"fmt"
)

const PkgName string = "pkg1"

var PkgNameVar string = getPkgName()

func init() {
	fmt.Println("pkg1.go ... init method invoked")
}

func getPkgName() string {
	fmt.Println("pkg1 ... getPkgName ... PkgName:", PkgName)
	return PkgName
}
