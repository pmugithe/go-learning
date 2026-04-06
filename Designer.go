package main

import "fmt"

type Designer struct {
	Name   string
	YOE    int
	Salary float64
}

func (d Designer) Introduce() string {
	return fmt.Sprintf("Hi I'm %s, a Designer with %d years experience", d.Name, d.YOE)
}

func (d Designer) Contribute() string {
	return fmt.Sprintf("%s designs beautiful UIs", d.Name)
}

func (d Designer) GetSalary() float64 {
	return d.Salary
}
