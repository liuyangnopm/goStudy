package pkg2

import (
	"fmt"
)

const PkgName string = "pkg2"

var PkgNameVar string = getPkgName()

func init() {
	fmt.Println("pkg2.go ... init method invoked")
}

func getPkgName() string {
	fmt.Println("pkg2 ... getPkgName ... PkgName:", PkgName)
	return PkgName
}
