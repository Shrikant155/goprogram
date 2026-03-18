package os

import (
	"fmt"
	"os"
)

func Createfile() {
	file, err := os.Create("myfile.txt")
	if err !=nil{
		fmt.Println("errrcreating file",err)
		return
	}
	defer file.Close()
fmt.Println("created")
// List()
}
func List(){
	fmt.Println("ok")
}
