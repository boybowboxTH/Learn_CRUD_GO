package main

import (
	"encoding/json"
	"fmt"
)

type Employee struct {
	ID           int
	EmployeeName string
	Tel          string
	Email        string
}

func Jsondata() {
	data, _ := json.Marshal(&Employee{101, "boy", "08100000", "test@gmail.com"})
	fmt.Println(string(data))
}
