# Golang
## 1.定义变量、fmt包等
```go
package main

import (
	"fmt"
)
func main() {
	fmt.Println("Hello, World!")
}

```
### 1.1 Print和Prinln
`Print`：无法换行输出
`Println`：可以换行输出
`Printf`：格式化输出.eg:`fmt.Printf("%v",a)`

### 1.2 定义变量
正常定义：
```go
	var a int = 5
	var b int = 10
	var sum int = a + b
	fmt.Println("Sum:", sum)
```
类型推导
```go
a := 10
```
### 1.3 声明变量
`var 变量名称 type`
比如：var name string
```go
	var name string
	fmt.Println(name)
```
变量如果声明后没有初始化值为空
```go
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

    // 这里的括号中可以不写类型，自动推导
	var (
		a1 int    = 100
		b1 string = "Hello"
		c1 bool   = true
	)
	fmt.Println("a1:", a1, "b1:", b1, "c1:", c1)
```

### 1.4 短变量声明法
在`函数的内部`，可以使用,`:=`来声明并初始化变量
```go
	username1 := "NewUser"
	fmt.Println("Username:", username1)
	fmt.Printf("%T", username1)
```
声明多个变量
```go
	k, l, m := 12, "go", true
	fmt.Println("k:", k, "l:", l, "m:", m)
	fmt.Printf("k type: %T, l type: %T, m type: %T\n", k, l, m)
```
### 1.5 匿名变量
在使用多重赋值时，如果想忽略某个值，可以使用匿名变量(anonymous variable)
匿名变量用一个下划线表示:`_`
```go
func getUserInfo() (string, int) {
	return "User Info", 42
}

// 可以这样调用
	var username111, _ = getUserInfo()
	fmt.Println(username111)
```
### 1.6 常量
相对于变量，常量是恒定不变的值，多用于定义程序运行期间不会改变的值。常量的声明和变量的声明相似，只是把`var`变成了`const`,常量在定义的时候必须赋值。
1. 使用`const`定义常量
```go
const pi = 3.14 
// 定义多个常量
const (
    a = 'a'
    b = 3
)
```
同时声明多个常量时，如果省略了值，表示和上面一行值相同
```go
const (
	aa = 'a'
	bb
	c
	d = 111
	e
)

输出：
aa =  97
bb =  97
c =  97
d =  111
e =  111

```
#### 1.6.1 iota
iota是golang语言的常量计数器，只能在常量的表达式中使用
iota在const关键字出现时将被重置为0（const内部的第一行）后续自增
```go
	const (
		ccc = iota
		ddd
	)
	fmt.Println(ccc, ddd)

输出：
0 1


const (
_ = iota // 忽略第一个值
one
two
three
)
fmt.Println("one:", one, "two:", two, "three:", three)
输出：one: 1 two: 2 three: 3


const (
n1, n2 = iota + 1, iota + 2
n3, n4
n5, n6
)
fmt.Println("n1:", n1, "n2:", n2, "n3:", n3, "n4:", n4, "n5:", n5, "n6:", n6)
输出：n1: 1 n2: 2 n3: 2 n4: 3 n5: 3 n6: 4
```
### 1.7 Go语言代码风格
- 一行代码写好不用加分号
- 运算符左右建议各加一个空格
- 代码风格固定