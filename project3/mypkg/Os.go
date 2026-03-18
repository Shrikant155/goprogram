package mypkg

import (
	"fmt"
)

func Os(name string) string {
	fmt.Println("this is os package")
	return "hello" + name
}
func Add(a, b, c int) int {
	return a + b + c
}
func Add_Mul(a, b, c int) (int, int) {
	return a + b, a * c
}

// arrya fnction
func Array() {
	//first way for array
	var name [4]int
	name[0] = 34
	name[1] = 20
	name[2] = 40
	fmt.Println(name)
	//second way for array
	var name1 = [5]int{1, 2, 3, 4, 5}
	fmt.Println(name1)
	//thirds way
	name3 := [5]int{10, 20, 30, 40, 50}
	fmt.Println(name3)
}

// func for slicing
func Slic_f() {
	name := []int{1, 2, 3, 4} //it is no size that why it is slise
	name = append(name, 10, 20, 30, 40)
	fmt.Println(name[5:])
	fmt.Printf("%T", name)
	nuum1 := make([]int, 3, 5)
	nuum1 = append(nuum1, 10, 20, 30, 40, 20, 30)
	fmt.Println(nuum1)
}

// IF ELSE IN GOLANG PROGRAMS ALL
func IF_ELSE() {
	fmt.Println("hell if else")
	fmt.Println("enter no")
	var x int
	fmt.Scan(&x)
	if x > 30 {
		fmt.Println("greter")
	} else {
		fmt.Println("sma")
	}
}

// switch
func SWITCH_FUN() {
	var month string
	fmt.Println("enter month")
	fmt.Scan(&month)
	switch month {
	case "jan", "jaully":
		fmt.Println("sunday")
	case "feb", "dec":
		fmt.Println("monday")
	default:
		fmt.Println("deafutl")
	}
}

// function for for loop
func FOR_LOOP() {
	fmt.Println("for loop example")
	for i := 1; i < 11; i++ {
		fmt.Println(i)
	}
	num := []int{10, 20, 30, 40, 50}
	for index, value := range num {
		fmt.Println(index, value)
	}

}
