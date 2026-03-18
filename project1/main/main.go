package main

import (
	"bufio"
	"fmt"
	"os"
	"project1/util"
	
)

func main() {
	fmt.Println(" i am in main")
	util.Ok()
	util.CreateFile()
	var name string
	fmt.Println("enter somethings")
	r:=bufio.NewReader(os.Stdin)
	name,_=r.ReadString('\n')
	fmt.Println("something=",name)

}