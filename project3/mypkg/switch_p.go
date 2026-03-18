package mypkg

import "fmt"

func Switch_demo() {
	fmt.Println("switch function")
	fmt.Println("enter your choice 1 to 10")
	var ch int
	fmt.Scan(&ch)
	switch ch {
	case 1:
		fmt.Println("Rama – Prince of Ayodhya and incarnation of Vishnu.")
	case 2:
		fmt.Println("Sita – Daughter of Janaka and wife of Rama.")
	case 3:
		fmt.Println("Lakshmana – Loyal younger brother of Rama.")
	case 4:
		fmt.Println("Hanuman – Devotee of Rama and son of the wind god.")
	case 5:
		fmt.Println("Sugriva – King of Kishkindha and ally of Rama.")
	case 6:
		fmt.Println("Vali – Brother of Sugriva and mighty Vanara warrior.")
	case 7:
		fmt.Println("Ravana – King of Lanka and abductor of Sita.")
	case 8:
		fmt.Println("Vibhishana – Brother of Ravana who supported Rama.")
	case 9:
		fmt.Println("Jatayu – Vulture king who tried to save Sita.")
	case 10:
		fmt.Println("Dasharatha – King of Ayodhya and father of Rama.")
	default:
		fmt.Println("invalisd ")
	}
}
