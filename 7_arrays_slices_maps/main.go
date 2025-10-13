package main

import "fmt"

type floatMap map[string]float64

func (m *floatMap) output() {
	fmt.Println(m)
}

func main() {
	userNames := []string{}

	userNames = append(userNames, "Jane")
	userNames = append(userNames, "Jim")
	fmt.Println(userNames)

	makeUserNames := make([]string, 2, 5)
	makeUserNames = append(makeUserNames, "Julie")
	makeUserNames = append(makeUserNames, "Max")
	fmt.Println(makeUserNames)

	makeUserNames = append(makeUserNames, "Manuel")
	fmt.Println(makeUserNames)

	courseRatings := make(map[string]float64, 3)
	courseRatings["go"] = 4.7
	courseRatings["react"] = 4.8
	courseRatings["angular"] = 4.7
	fmt.Println(courseRatings)

	courseRatings2 := make(floatMap, 3)
	courseRatings2["go"] = 4.7
	courseRatings2["react"] = 4.8
	courseRatings2["angular"] = 4.7
	courseRatings2.output()

}
