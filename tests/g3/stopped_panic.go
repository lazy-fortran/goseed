package main

import "fmt"

func main() {
	defer func() { println("deferred") }()
	defer func() {
		if x := recover(); x != "first" {
			panic(x)
		}
		panic(fmt.Errorf("code %d", 3))
	}()
	panic("first")
}
