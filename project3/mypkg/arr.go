package mypkg

import "fmt"

func Array_demo() {
	fmt.Println("arrya examples")
	number := [10]int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
	for i := 0; i < len(number); i++ {
		fmt.Println(number[i])
	}
	var name [20]string
	name[0] = "bali"
	name[1] = "sugriv"
	name[3] = "hanuman"
	name[4] = "maruti"
	name[5] = "sitaram"
	name[6] = "datt"
	name[7] = "krushna"
	name[8] = "parshuram"
	name[9] = "sham"
	name[10] = "ram"
	fmt.Println(name)

}
