package main

import (
	"fmt"
	"project3/mypkg"

	"github.com/common-nighthawk/go-figure"
)

func Exter_pkg_demo() {
	myFigure := figure.NewFigure("DevOps", "", true)
	myFigure.Print()

	fmt.Println("\nWelcome to Go external package demo!")
}

func main() {

	//	os.Array()
	//	os.Slic_f()
	//
	// os.IF_ELSE()
	// os.SWITCH_FUN()
	// os.FOR_LOOP()
	// os.Map_f()
	// os.Slic_demo()
	// os.Array_demo()
	// os.Switch_demo()
	// os.Exter_pkg_demo()
	//Exter_pkg_demo()
mypkg.Demo()
}
