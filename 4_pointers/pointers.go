package main

import "fmt"

func main(){
	age := 32 // regular variable
	adultYears := getAdultYears(age)

	agePointer := &age

	fmt.Println("age: ", age)
	fmt.Println("Addult years: ", adultYears)
	fmt.Println("Pointer: ", agePointer)
	fmt.Println("Pointer value : ", *agePointer)
	fmt.Println("")

	getAdultYearsPointer(agePointer)
	fmt.Println(age)
}

func getAdultYears(age int) int {
	return age - 18
}

func getAdultYearsPointer(age *int) {
	*age = *age - 19
}
