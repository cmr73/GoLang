package person

import "fmt"

type Person struct {
	Name string
	Age  int
}

func (p Person) Display() string {
	return p.Name + " is " + fmt.Sprint(p.Age) + " years old."
}
