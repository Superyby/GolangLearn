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