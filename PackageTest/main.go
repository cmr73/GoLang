package main

//go mod init PackageTest
import (
	"PackageTest/person"
	"fmt"
)

func main() {
	p1 := person.Person{
		Name: "Ram",
		Age:  21,
	}
	fmt.Println("Name:", p1.Name)
	fmt.Println("Age:", p1.Age)
	fmt.Println(p1.Display())
}
