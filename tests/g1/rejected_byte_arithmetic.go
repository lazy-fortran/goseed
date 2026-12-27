package main

func f(s string) int {
	return int(s[0] + 200)
}

func main() {
	stop(f("a"))
}
