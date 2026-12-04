package main

import (
	"divetracker/diver"
	"fmt"
)

func main() {
	d, err := diver.New("123123", "Arthur", diver.RoleDiver1)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(d.Name, d.Role)
}
