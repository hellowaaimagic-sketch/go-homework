package main

import (
	"reflect"
	"testing"
)

func TestStudentStoreCRUD(t *testing.T) {
	store := &StudentStore{}

	alice, err := store.Add(Student{Name: "Alice", Age: 18, Grade: "A"})
	if err != nil {
		t.Fatalf("Add(Alice) unexpected error: %v", err)
	}
	bob, err := store.Add(Student{Name: "Bob", Age: 19, Grade: "B"})
	if err != nil {
		t.Fatalf("Add(Bob) unexpected error: %v", err)
	}
	if alice.ID() == "" || bob.ID() == "" {
		t.Fatalf("Add() IDs = %q, %q, want generated IDs", alice.ID(), bob.ID())
	}
	if alice.ID() == bob.ID() {
		t.Fatalf("Add() IDs = %q, %q, want unique IDs", alice.ID(), bob.ID())
	}

	got, err := store.Get(alice.ID())
	if err != nil {
		t.Fatalf("Get(%s) unexpected error: %v", alice.ID(), err)
	}
	if got != alice {
		t.Errorf("Get(%s) = %+v, want %+v", alice.ID(), got, alice)
	}

	updated := Student{id: alice.ID(), Name: "Alicia", Age: 20, Grade: "A"}
	if err := store.Update(updated); err != nil {
		t.Fatalf("Update(%+v) unexpected error: %v", updated, err)
	}
	got, err = store.Get(alice.ID())
	if err != nil {
		t.Fatalf("Get(%s) after update unexpected error: %v", alice.ID(), err)
	}
	if got != updated {
		t.Errorf("Get(%s) after update = %+v, want %+v", alice.ID(), got, updated)
	}

	if err := store.Delete(bob.ID()); err != nil {
		t.Fatalf("Delete(%s) unexpected error: %v", bob.ID(), err)
	}
	if _, err := store.Get(bob.ID()); err == nil {
		t.Fatalf("Get(%s) after delete error = nil, want not found", bob.ID())
	}

	wantList := []Student{updated}
	if gotList := store.List(); !reflect.DeepEqual(gotList, wantList) {
		t.Errorf("List() = %+v, want %+v", gotList, wantList)
	}
}

func TestStudentStoreAddIgnoresCallerID(t *testing.T) {
	store := &StudentStore{}
	got, err := store.Add(Student{id: "custom", Name: "Alice", Age: 18, Grade: "A"})
	if err != nil {
		t.Fatalf("Add() unexpected error: %v", err)
	}
	if got.ID() == "" || got.ID() == "custom" {
		// 调用方传入的 ID 会被仓库生成的值覆盖。
		t.Errorf("Add() ID = %q, want generated ID different from custom", got.ID())
	}
	if _, err := store.Get("custom"); err == nil {
		t.Error("Get(custom) error = nil, want not found")
	}
}

func TestStudentStoreAddSameStudentTwice(t *testing.T) {
	store := &StudentStore{}
	first, err := store.Add(Student{Name: "Alice", Age: 18, Grade: "A"})
	if err != nil {
		t.Fatalf("Add() unexpected error: %v", err)
	}
	second, err := store.Add(Student{Name: "Alice", Age: 18, Grade: "A"})
	if err != nil {
		t.Fatalf("Add() unexpected error: %v", err)
	}
	if first.ID() == second.ID() {
		t.Errorf("Add() twice IDs = %q, %q, want unique IDs", first.ID(), second.ID())
	}
	if got := store.List(); len(got) != 2 {
		t.Errorf("List() = %+v, want 2 students", got)
	}
}

func TestStudentStoreErrors(t *testing.T) {
	store := &StudentStore{}
	alice, err := store.Add(Student{Name: "Alice", Age: 18, Grade: "A"})
	if err != nil {
		t.Fatalf("Add(Alice) unexpected error: %v", err)
	}

	tests := []struct {
		name string
		run  func() error
	}{
		{
			name: "empty ID on update",
			run: func() error {
				return store.Update(Student{Name: "NoID", Age: 18, Grade: "B"})
			},
		},
		{
			name: "update missing student",
			run: func() error {
				return store.Update(Student{id: "9", Name: "Missing", Age: 18, Grade: "B"})
			},
		},
		{
			name: "delete missing student",
			run: func() error {
				return store.Delete("9")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.run(); err == nil {
				t.Errorf("%s: error = nil, want error", tt.name)
			}
		})
	}

	if _, err := store.Get("9"); err == nil {
		t.Error("Get(9) error = nil, want not found")
	}
	if _, err := store.Get(""); err == nil {
		t.Error("Get(\"\") error = nil, want not found")
	}

	got, err := store.Get(alice.ID())
	if err != nil {
		t.Fatalf("Get(%s) unexpected error: %v", alice.ID(), err)
	}
	if got != alice {
		t.Errorf("Get(%s) = %+v, want %+v", alice.ID(), got, alice)
	}
}

func TestStudentStoreDeleteKeepsOrder(t *testing.T) {
	store := &StudentStore{}
	var students []Student
	for _, st := range []Student{
		{Name: "Alice", Age: 18, Grade: "A"},
		{Name: "Bob", Age: 19, Grade: "B"},
		{Name: "Carol", Age: 20, Grade: "A"},
	} {
		added, err := store.Add(st)
		if err != nil {
			t.Fatalf("Add(%+v) unexpected error: %v", st, err)
		}
		students = append(students, added)
	}

	if err := store.Delete(students[1].ID()); err != nil {
		t.Fatalf("Delete(%s) unexpected error: %v", students[1].ID(), err)
	}

	want := []Student{students[0], students[2]}
	if got := store.List(); !reflect.DeepEqual(got, want) {
		t.Errorf("List() after Delete(%s) = %+v, want %+v", students[1].ID(), got, want)
	}
}

func TestStudentStoreListReturnsCopy(t *testing.T) {
	store := &StudentStore{}
	alice, err := store.Add(Student{Name: "Alice", Age: 18, Grade: "A"})
	if err != nil {
		t.Fatalf("Add(Alice) unexpected error: %v", err)
	}

	got := store.List()
	got[0].Name = "Mutated"
	got[0].id = "999"
	if store.List()[0] != alice {
		// List 返回副本，调用方改切片不能影响仓库里的学生。
		t.Errorf("List() returned internal slice, mutation leaked: %+v", store.List())
	}
}

func TestStudentStoreEmptyList(t *testing.T) {
	store := &StudentStore{}
	if got := store.List(); len(got) != 0 {
		t.Errorf("List() on empty store = %+v, want empty", got)
	}
	if _, err := store.Get("1"); err == nil {
		t.Error("Get(1) on empty store error = nil, want not found")
	}
}

func TestStudentStoreFailedOpsLeaveStoreUnchanged(t *testing.T) {
	store := &StudentStore{}
	alice, err := store.Add(Student{Name: "Alice", Age: 18, Grade: "A"})
	if err != nil {
		t.Fatalf("Add(Alice) unexpected error: %v", err)
	}

	if err := store.Update(Student{id: "9", Name: "Missing", Age: 18, Grade: "B"}); err == nil {
		t.Fatal("Update missing error = nil, want error")
	}
	if err := store.Delete("9"); err == nil {
		t.Fatal("Delete missing error = nil, want error")
	}

	want := []Student{alice}
	if got := store.List(); !reflect.DeepEqual(got, want) {
		t.Errorf("List() after failed ops = %+v, want %+v", got, want)
	}
}

func TestStudentStoreDeletedIDIsNotReused(t *testing.T) {
	store := &StudentStore{}
	alice, err := store.Add(Student{Name: "Alice", Age: 18, Grade: "A"})
	if err != nil {
		t.Fatalf("Add(Alice) unexpected error: %v", err)
	}
	if err := store.Delete(alice.ID()); err != nil {
		t.Fatalf("Delete(%s) unexpected error: %v", alice.ID(), err)
	}

	bob, err := store.Add(Student{Name: "Bob", Age: 19, Grade: "B"})
	if err != nil {
		t.Fatalf("Add(Bob) unexpected error: %v", err)
	}
	if bob.ID() == alice.ID() {
		// 删除后继续递增，避免旧 ID 指向新学生。
		t.Errorf("Add() after delete ID = %q, want different from deleted ID %q", bob.ID(), alice.ID())
	}
}
