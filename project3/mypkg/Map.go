package mypkg

import "fmt"

func Map_f() {
fmt.Println("this is map function")
records := make(map[string]int)
records["q"]=200
records["p"]=20000
records["s"]=10
fmt.Println(records["q"])

val,exist:=records["s"]

fmt.Println(val,exist)

delete(records,"q")

student:=make(map[string]string)
student["name"]="shrikant"
student["city"]="solapur"
student["village"]="kasegaon"
//for i:=0;i<len(student);i++{
fmt.Println(student["name"])



}
