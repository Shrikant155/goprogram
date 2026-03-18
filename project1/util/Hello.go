package util

import (
	"bufio"
	"fmt"
	"os"
)
func Ok(){
	fmt.Println("this are related to write into file")
	f,err:=os.Create("out.txt")
	if err!=nil{
		fmt.Println("error",err)
		return
	}
	defer f.Close()
	fmt.Fprintln(f,"i visited yeterday kolhpur")
	fmt.Fprintln(f,"i am in home today")
	fmt.Fprintf(f,"%f",29.49)
r,err:=os.Open("out.txt")
if err!=nil{
	fmt.Println("errr",err)
	return
}
defer r.Chdir()
var line string
reader :=bufio.NewReader(r)
line,_=reader.ReadString('\n')
fmt.Println(line)

}