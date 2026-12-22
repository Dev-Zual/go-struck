package main

import "fmt"

type Student struct {
	name  string
	age   int
	marks int
}

func (s Student) displayStudent() {
	// fmt.Println("method")
	fmt.Println(s.name)
	fmt.Println(s.age)
	fmt.Println(s.marks)

}

func (s Student) isPasses() bool {

	if s.marks >= 50 {
		return true
	} else {
		return false
	}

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

	for _, student := range students {
		student.displayStudent()
		if student.isPasses() {
			fmt.Println(student.name, "Passed")
		} else {
			fmt.Println(student.name, "Failed")
		}
	}

	// findAllStudents(students)
	getAverage(students)
	getHighestMarkStudent(students)

}

// func findAllStudents(students []Student) {

// 	for _, student := range students {
// 		fmt.Println("name: ", student.name)
// 		fmt.Println("age: ", student.age)
// 		fmt.Println("mark ", student.marks)
// 	}

// }

func getAverage(students []Student) {

	var sum int
	for _, student := range students {
		sum += student.marks
	}
	average := sum / len(students)

	fmt.Println("Average Marks' ", average)

}

func getHighestMarkStudent(students []Student) {

	highestMarkStudent := students[0]

	for _, student := range students {

		if student.marks > highestMarkStudent.marks {
			highestMarkStudent = student
		}
	}
	fmt.Println("Highest Mark student!")
	fmt.Println("name", highestMarkStudent.name)
	fmt.Println("Age: ", highestMarkStudent.age)
	fmt.Println("Mark: ", highestMarkStudent.marks)

}
