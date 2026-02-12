package lib

import "fmt"

func ShowMenu(){
	TEMP_MENU := []string{
		"Reamur",
		"Fahrenheit",
		"Kelvin",
	}

	fmt.Println("-- MENU --")
	for i := range len(TEMP_MENU) {
		fmt.Printf("%d %v\n", i, TEMP_MENU[i])
	}
}