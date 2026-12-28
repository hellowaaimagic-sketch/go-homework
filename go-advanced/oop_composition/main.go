package main

func main() {
	e := Employee{
		Person: Person{
			Name: "Eva",
			Age:  18,
		},
		EmployeeID: 888,
	}

	e.PrintInfo()
}
