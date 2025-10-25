package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	ID   int
	Name any
}

func main() {
	u := User{ID: 2, Name: "Charlie"}

	data, _ := json.Marshal(struct {
		Identifier int `json:"id"`
		FullName   any `json:"full_name"`
	}{
		Identifier: u.ID,
		FullName:   u.Name,
	})

	fmt.Println(string(data))

}
