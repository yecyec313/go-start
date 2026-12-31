package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
)

type PersonA struct {
	int
	string
	float64
}

type PersonXml struct {
	Name      string `json:"first_name" xml:"name"`
	Age       int    `json:"age,omitempty" xml:"age"`
	Family    string `json:"last_name" xml:"lastName"`
	Gender    string `json:"gender" xml:"gender"`
	Height    int    `json:"height" xml:"height"`
	Weight    int    `json:"weight" xml:"weight"`
	HairColor string `json:"hair_color" xml:"hairColor"`
}

func marshal() {
	person := PersonXml{Name: "Milad", Family: "Haddadi", Gender: "Male", Height: 170, Weight: 70, HairColor: "Black"}

	personJson, _ := json.MarshalIndent(person, "", "	")

	println(string(personJson))

	personJson, _ = xml.MarshalIndent(person, "", "	")

	println(string(personJson))
	apiResponse := struct {
		ResultCode        int
		ResultMassage     string
		TransactionAmount float64
		TransactionTime   string
	}{
		ResultCode:        0,
		ResultMassage:     "success",
		TransactionAmount: 100,
		TransactionTime:   "2020-01-01T00:00:00",
	}
	fmt.Printf("API Response: %+v \n", apiResponse)
	personA := PersonA{1, "Alireza", 19.75}

	fmt.Printf("Person: %+v \n", personA)
}
