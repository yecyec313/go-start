package main

import (
	"fmt"
	"io"
	"os"
	"sort"
)

type Person struct {
	Name   string
	Age    int
	Family string
}

func initPerson() map[string]Person {
	a := make([]int, 0)
	a = append(a, 1, 2, 3, 4, 5)
	persons := make(map[string]Person)
	persons["12121212121"] = Person{"aliyawewewer", 33, "5555"}
	persons["343434"] = Person{"aliyaryuyuyu", 36663, "6666"}
	persons["12121435451"] = Person{"aliyar", 33, "nasrolluy"}
	persons["12121"] = Person{"aliyarwew", 33, "nasrowwwwlluy"}
	person2 := new(Person)
	person2.Age = 30
	person2.Name = "aliooo"
	person2.Family = "nasolllll"
	fmt.Println(person2, a)
	person4 := NewPerson("aas", 121, "asasasas")
	fmt.Printf("%T\n,%v\n,%v\n", person2, person2, person4)

	return persons
}

func sortSlice(slice1 []int) {
	sort.Slice(slice1, func(i, j int) bool {
		return slice1[i] < slice1[j]
	})
	fmt.Printf("%v\n", slice1)

}

func algorithmSortD(nums []int) {
	for i := range nums {
		maxIdx := i
		for j := i + 1; j < len(nums); j++ {
			if nums[j] > nums[maxIdx] {
				maxIdx = j
			}
		}
		nums[i], nums[maxIdx] = nums[maxIdx], nums[i]
	}
}

func CopyFile(destinationName, sourceName string) (written int64, err error) {
	source, err := os.Open(sourceName)
	if err != nil {
		return
	}
	defer source.Close()
	destination, err := os.Create(destinationName)
	if err != nil {
		return
	}
	defer destination.Close()
	return io.Copy(destination, source)
}

// factory
func NewPerson(name string, age int, family string) *Person {
	return &Person{Name: name, Age: age, Family: family}
}

// type checking
func Print(input interface{}) {
	switch input.(type) {
	case string:
		fmt.Println("String:", input)
	case int:
		fmt.Println("Integer:", input)
	case bool:
		fmt.Println("Boolean:", input)
	case []int:
		fmt.Println("Slice:", input)
	case map[string]int:
		fmt.Println("Map:", input)
	case Person:
		fmt.Println("Person:", input)
	}
}
