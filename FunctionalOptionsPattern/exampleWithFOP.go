package main

import "fmt"

type PersonFOP struct {
	Name      string
	Age       int
	Family    string
	Gender    string
	Height    int
	Weight    int
	HairColor string
}

type PersonOptions func(*PersonB)

func main() {

	person := NewPerson(SetName("Maryam"), SetFamily("Rezaei"), SetAge(23), SetGender("Female"), SetHeight(175), SetWeight(70), SetHairColor("Black"))

	fmt.Printf("Person : %+v", person)

}

func NewPerson(options ...PersonOptions) *PersonB {
	person := &PersonB{Name: "Alireza", Age: 23}
	for _, option := range options {
		option(person)
	}
	return person
}

func SetName(name string) PersonOptions {
	return func(person *PersonB) {
		person.Name = name
	}
}

func SetAge(age int) PersonOptions {
	return func(person *PersonB) {
		person.Age = age
	}
}

func SetFamily(family string) PersonOptions {
	return func(person *PersonB) {
		person.Family = family
	}
}

func SetGender(gender string) PersonOptions {
	return func(person *PersonB) {
		person.Gender = gender
	}
}

func SetHeight(height int) PersonOptions {
	return func(person *PersonB) {
		person.Height = height
	}
}

func SetWeight(weight int) PersonOptions {
	return func(person *PersonB) {
		person.Weight = weight
	}
}

func SetHairColor(hairColor string) PersonOptions {
	return func(person *PersonB) {
		person.HairColor = hairColor
	}
}
