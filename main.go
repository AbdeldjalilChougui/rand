package main

import (
	"fmt"
	"math/rand"
)

func main () {
	rand.Seed(30)
	fmt.Println(rand.Intn(5))
}