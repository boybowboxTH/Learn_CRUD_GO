package main

import (
	"fmt"
	"net/http"
	"time"
)

func greet(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello World! %s", time.Now())
}

func main() {
	JsondataUn()
	Main2()
	Main3()

	http.HandleFunc("/", greet)
	http.ListenAndServe(":8080", nil)
}
