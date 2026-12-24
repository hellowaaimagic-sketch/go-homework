package main

import "fmt"

func main() {
	store := &StudentStore{}

	john, err := store.Add(Student{Name: "John Doe", Age: 20, Grade: "A"})
	if err != nil {
		fmt.Println("Add error:", err)
		return
	}

	st, err := store.Get(john.ID())
	if err != nil {
		fmt.Println("Get error:", err)
		return
	}
	fmt.Println("Student:", st)

	updated := st
	updated.Name = "Jane Doe"
	updated.Age = 21
	if err := store.Update(updated); err != nil {
		fmt.Println("Update error:", err)
		return
	}
	fmt.Println("List after update:", store.List())

	if err := store.Delete(john.ID()); err != nil {
		fmt.Println("Delete error:", err)
		return
	}
	fmt.Println("List after delete:", store.List())

	if err := store.Update(Student{Name: "NoID", Age: 18, Grade: "B"}); err != nil {
		fmt.Println("Update error:", err)
	}
}
