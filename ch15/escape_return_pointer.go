package main

import "fmt"

type User struct {
	Name string
	Age  int
}

// 返回指针 -> 变量逃逸到堆上
func NewUser(name string) *User {
	u := User{Name: name} // &u 逃逸到堆上
	return &u
}

// 值传递 -> 变量留在栈上
func ProcessUser(u User) int {
	age := u.Age // age 留在栈上
	return age + 1
}

func main() {
	u := NewUser("tom")
	fmt.Printf("User: %+v\n", u)
	fmt.Println(ProcessUser(*u))
}
