package main

import (
	"fmt"
)

const pi = 3.14
const (
	aa = 'a'
	bb
	c
	d = 111
	e
)

func main() {
	fmt.Println("Hello, World!")
	var a int = 5
	var b int = 10
	var sum int = a + b
	fmt.Println("Sum:", sum)

	// 第一种定义方式
	var name string = "GoLang"
	fmt.Println(name)

	// 第二种定义方式 类型推导
	var username = "User123"
	fmt.Println(username)

	// 一次定义多个变量
	var x, y, z int
	x, y, z = 1, 2, 3
	fmt.Println("x:", x, "y:", y, "z:", z)

	var (
		a1 int    = 100
		b1 string = "Hello"
		c1 bool   = true
	)
	fmt.Println("a1:", a1, "b1:", b1, "c1:", c1)

	username1 := "NewUser"
	fmt.Println("Username:", username1)
	fmt.Printf("%T\n", username1)

	k, l, m := 12, "go", true
	fmt.Println("k:", k, "l:", l, "m:", m)
	fmt.Printf("k type: %T, l type: %T, m type: %T\n", k, l, m)

	var username111, _ = getUserInfo()
	fmt.Println(username111)

	fmt.Println("aa = ", aa)
	fmt.Println("bb = ", bb)
	fmt.Println("c = ", c)
	fmt.Println("d = ", d)
	fmt.Println("e = ", e)

	const (
		ccc = iota
		ddd
	)
	fmt.Println(ccc, ddd)

	const (
		_ = iota // 忽略第一个值
		one
		two
		three
	)
	fmt.Println("one:", one, "two:", two, "three:", three)

	const (
		n1, n2 = iota + 1, iota + 2
		n3, n4
		n5, n6
	)
	fmt.Println("n1:", n1, "n2:", n2, "n3:", n3, "n4:", n4, "n5:", n5, "n6:", n6)
}
func getUserInfo() (string, int) {
	return "User Info", 42
}
