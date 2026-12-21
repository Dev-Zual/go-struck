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
	getAverage(students)

}

func findAllStudents(students []Student) {

	for _, student := range students {
		fmt.Println("name: ", student.name)
		fmt.Println("age: ", student.age)
		fmt.Println("mark ", student.marks)
	}

}

func getAverage(students []Student) {

	var sum int
	for _, student := range students {
		sum += student.marks
	}
	average := sum / len(students)

	fmt.Println("Average Marks' ", average)

}
