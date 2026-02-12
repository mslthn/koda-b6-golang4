package main

import (
	"fmt"
	"koda-b6-golang4/lib"
)

func main(){

	var source float64
	fmt.Print("Masukkan suhu (C): ")
	fmt.Scan(&source)
	
	lib.ShowMenu()

	var target int
	fmt.Print("Masukkan target (1-3): ")
	fmt.Scan(&target)

	lib.KonversiSuhu(target, source)
}