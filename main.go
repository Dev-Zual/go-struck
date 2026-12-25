package main

import "fmt"

type Student struct {
	name  string
	age   int
	marks int
}

type Students []Student

func (s Students) displayAll() {
	for _, student := range s {
		fmt.Println("new Name :", student.name)
		fmt.Println("Age :", student.age)
		fmt.Println("Marks :", student.marks)
	}
}

func (s Student) isPasses() bool {

	if s.marks >= 50 {
		return true
	} else {
		return false
	}

}

func (s *Student) updateMarks(newMark int) {
	s.marks = newMark

	fmt.Println("new mark", s.marks)
}

func (s *Student) increaseMarks(amount int) {
	s.marks += amount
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

	newStudents := Students{
		{name: "zual", age: 28, marks: 87},
		{name: "zabbar", age: 50, marks: 65},
	}

	newStudents.displayAll()

	for i := range students {

		// calling custom type method

		var newMark int
		fmt.Print("enter a mark :")
		if _, err := fmt.Scan(&newMark); err != nil {
			fmt.Println(" invalid input!")
			continue
		}
		students[i].updateMarks(newMark)
		students[i].increaseMarks(5)
		fmt.Println("increase marks", students[i].name, students[i].marks)
		if students[i].isPasses() {
			fmt.Println(students[i].name, "Passed")
		} else {
			fmt.Println(students[i].name, "Failed")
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

	if len(students) == 0 {
		fmt.Println("no students available!")
		return
	}

	var sum int
	for _, student := range students {
		sum += student.marks
	}
	average := float64(sum) / float64(len(students))

	fmt.Println("Average Marks' ", average)

}

func getHighestMarkStudent(students []Student) {

	if len(students) == 0 {
		fmt.Println("no students available!")
		return
	}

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
