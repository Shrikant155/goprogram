package mypkg

import (
	"fmt"
	"os"
)

func Demo() {
	//slice program
	fmt.Println("hello golang")
	
	//array
	
	fmt.Println("1=forloop 2=slice 3 array 4=cliarg")
	fmt.Println("enter choice")
	
	var ch int

	fmt.Scan(&ch)
	switch ch{
	case 1:
		for i:=0;i<10;i++{
		fmt.Println(i)
		}
	case 2:
	number := []int{}
	number = append(number, 10, 20, 30)
	fmt.Println(number)
	
  case 3:
	arr:=[5]int{}
	arr[0]=10
	fmt.Println(arr)
	
	case 4:
	num:=os.Args[1]
	num2:=os.Args[2]
	num4:=os.Args[3]

	fmt.Println("arguments of cli is",num,num2,num4)
	
	if os.Args[1] =="40" && os.Args[2]=="Shrikant"{
		fmt.Println("this is equal")
  } else {
		fmt.Println("this not same or eqaul")
	} 
	default:
		fmt.Println("exites")
	}
}
