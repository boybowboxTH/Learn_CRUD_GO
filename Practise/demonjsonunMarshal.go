package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type employee struct {
	ID           int
	EmployeeName string
	Tel          string
	Email        string
}

func JsondataUn() {
	e := employee{}
	err := json.Unmarshal([]byte(`{"ID":101,"EmployeeName":"boy","Tel":"081100000","Email":"user@gmail.com"}`), &e)

	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(e.EmployeeName)
}
