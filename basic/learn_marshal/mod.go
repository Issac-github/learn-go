package learn_marshal

import (
	"encoding/json"
	"fmt"
	"reflect"
)

type Person struct {
	Name   string `json:"name"`
	Age    int    `json:"age"`
	Gender string
}

func (p *Person) SetPerson(name string, age int, gender string) {
	p.Name = name
	p.Age = age
	p.Gender = gender
}

func (p *Person) GetMarshalPerson() string {
	data, err := json.Marshal(p)
	if err != nil {
		return ""
	}
	return string(data)
}

func (p *Person) UnmarshalPerson(data string) {
	var person Person
	err := json.Unmarshal([]byte(data), &person)
	if err != nil {
		fmt.Println("Error unmarshalling data:", err)
		return
	}
	*p = person
}

type Per struct {
	Name string `json:"name"`
	Age  int    `json: "age"`
}

func MarshalPerson() {
	h := Per{
		Name: "Alice",
		Age:  30,
	}
	field, _ := reflect.TypeOf(Per{}).FieldByName("Name")
	fmt.Println(field.Tag.Get("json"))

	fmt.Println(h, h, 1111)

	p := Person{
		Name:   "Alice",
		Age:    30,
		Gender: "female",
	}
	fmt.Println(p)
	p.SetPerson("Bob", 25, "male")
	str := p.GetMarshalPerson()
	fmt.Println(str)
	p.UnmarshalPerson(str)
	fmt.Println(p)
}
