package main

import (
	"bytes"
	"testing"
)

func TestEmployeePromotedFields(t *testing.T) {
	e := Employee{
		Person: Person{
			Name: "Eva",
			Age:  18,
		},
		EmployeeID: 888,
	}

	if e.Person.Name != "Eva" || e.Name != "Eva" {
		t.Errorf("Name = %q / %q, want %q", e.Person.Name, e.Name, "Eva")
	}
	if e.Person.Age != 18 || e.Age != 18 {
		t.Errorf("Age = %d / %d, want 18", e.Person.Age, e.Age)
	}
	if e.EmployeeID != 888 {
		t.Errorf("EmployeeID = %d, want 888", e.EmployeeID)
	}

	var buf bytes.Buffer
	e.printInfo(&buf)
	want := "Name: Eva, Age: 18, EmployeeID: 888\n"
	if buf.String() != want {
		t.Fatalf("printInfo() = %q, want %q", buf.String(), want)
	}
}
