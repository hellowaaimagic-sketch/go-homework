package main

import (
	"errors"
	"fmt"
	"strconv"
)

type Student struct {
	id    string
	Name  string
	Age   int
	Grade string
}

func (st Student) ID() string {
	return st.id
}

type StudentStore struct {
	students []Student
	nextID   int
}

func (s *StudentStore) Add(st Student) (Student, error) {
	s.nextID++
	// ID 由仓库生成，调用方传入的值会被覆盖。
	st.id = strconv.Itoa(s.nextID)
	s.students = append(s.students, st)
	return st, nil
}

func (s *StudentStore) Get(id string) (Student, error) {
	st, i := s.find(id)
	if i < 0 {
		return Student{}, fmt.Errorf("student %s not found", id)
	}
	return st, nil
}

func (s *StudentStore) Update(st Student) error {
	if st.id == "" {
		return errors.New("student ID is empty")
	}
	_, i := s.find(st.id)
	if i < 0 {
		return fmt.Errorf("student %s not found", st.id)
	}
	// 身份以仓库里已有记录为准，更新只改资料字段。
	st.id = s.students[i].id
	s.students[i] = st
	return nil
}

func (s *StudentStore) Delete(id string) error {
	_, i := s.find(id)
	if i < 0 {
		return fmt.Errorf("student %s not found", id)
	}
	s.students = append(s.students[:i], s.students[i+1:]...)
	return nil
}

func (s *StudentStore) List() []Student {
	// 返回副本，避免调用方改到仓库里的学生。
	out := make([]Student, len(s.students))
	copy(out, s.students)
	return out
}

func (s *StudentStore) find(id string) (Student, int) {
	for i, st := range s.students {
		if st.id == id {
			return st, i
		}
	}
	return Student{}, -1
}
