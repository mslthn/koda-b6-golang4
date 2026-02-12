package lib

import (
	"errors"
	"fmt"
)

func KonversiSuhu(target int, celcius float64) (float64, error) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(r)
		}
	}()

	// ShowMenu()
	
	switch target {
	case 1: // REAMUR
		hasil := float64(4) / 5 * celcius
		fmt.Println("Hasil konversi celcius ke reamur: ", hasil)
		return hasil, nil
	case 2: //FAHRENHEIT
		hasil := (float64(9) / 5 * celcius) + 32
		fmt.Println("Hasil konversi celcius ke fahrenheit: ", hasil)
		return hasil, nil
	case 3: //KELVIN
		hasil := (celcius + 273)
		fmt.Println("Hasil konversi celcius ke kelvin: ", hasil)
		return hasil, nil
	default:
		err := errors.New("error: pilihan menu tidak sesuai")
		panic(err)
	}
}
