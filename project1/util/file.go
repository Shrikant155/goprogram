package util

import (
	"fmt"
	"os"
)
func CreateFile(){
	f,_:=os.Create("abc.txt")
	
	
	defer f.Close()
	fmt.Fprintln(f,"hello")

}