package main

func f(s string, i int) int {
	return int(s[i])
}

func main() {
	stop(f("abc", 3))
}
