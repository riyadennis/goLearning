package main

import "fmt"

func main() {
	data := [][]string{
		{"red", "green", "blue"},
		{"apple", "orange", "banana"},
	}

	for _, d := range data {
		for _, i := range d {
			fmt.Println(i)
		}
	}

	data = append(data, []string{"uk", "us", "uae"})

	fmt.Printf("new array %v", data[2:])

}
