package main

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type point struct {
	X, Y int
	name string
}

type list []point

func (l list) Len() int           { return len(l) }
func (l list) Less(i, j int) bool { return l[i].X < l[j].X }
func (l list) Swap(i, j int)      { l[i], l[j] = l[j], l[i] }

func main() {
	fmt.Println("hello", 1, 2.5, true, nil, 'x', "é")
	l := list{{3, 1, "c"}, {1, 2, "a"}, {2, 3, "b"}}
	sort.Sort(l)
	fmt.Printf("%v %+v %#v\n", l, l[0], l[1])
	fmt.Printf("%5d|%-5d|%05d|%x|%X|%o|%b|%c|%q|%U\n", 42, 42, 42, 255, 255, 8, 5, 'A', 'B', 0x1F600)
	fmt.Printf("%8.3f|%g|%e|%G|%v\n", 3.14159, 1e100, 123456.789, 1e-10, float32(0.1))
	fmt.Printf("%s|%10s|%-10s|%q|%x\n", "abc", "abc", "abc", "a\"b\n", "hex")
	fmt.Printf("%v %v %T %T\n", []int{1, 2}, map[string]int{"a": 1}, l, 3.5)
	fmt.Printf("%p %t %v\n", nil, true, errors.New("wrong"))
	fmt.Printf("%d %!|%z\n", "x", 3)
	x, err := strconv.ParseFloat("2.718281828459045", 64)
	fmt.Println(x, err)
	_, err = strconv.Atoi("12a")
	fmt.Println(err)
	fmt.Println(strings.Split("a,b,c", ","), strings.Replace("aaa", "a", "b", 2), strings.ToUpper("straße"))
	for _, f := range []float64{0, 1, 0.1, 1.0 / 3, 1e21, 1e20, 5e-324, 1.7976931348623157e308, 123456789, 0.000001} {
		fmt.Print(f, " ", strconv.FormatFloat(f, 'e', -1, 64), " ", strconv.FormatFloat(f, 'f', 3, 32), "\n")
	}
	fmt.Fprintln(os.Stdout, uint8(200), int8(-100), uint64(1<<63), complex(1, -2))
	var p *point
	fmt.Println(p == nil, &l[0])
}
