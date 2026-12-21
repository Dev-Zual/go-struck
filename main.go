package main

import "fmt"

type Student struct {
	name  string
	age   int
	marks int
}

func main() {

	students := []Student{
		{
			name:  "karim",
			age:   20,
			marks: 85,
		},
		{
			name:  "rahim",
			age:   22,
			marks: 75,
		},
	}

	findAllStudents(students)

}

func findAllStudents(students []Student) {

	for _, student := range students {
		fmt.Println("name: ", student.name)
		fmt.Println("age: ", student.age)
		fmt.Println("mark ", student.marks)
	}

}
