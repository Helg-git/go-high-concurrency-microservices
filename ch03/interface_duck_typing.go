package main
import (
    "fmt"
)

type Speaker interface {
    Speak() string
}

type Dog struct{}
func (d Dog) Speak() string { return "汪汪" }

type Cat struct{}
func (c Cat) Speak() string { return "喵喵" }

func makeSound(s Speaker) { fmt.Println(s.Speak()) }

func main() {
    var s Speaker
    s = Dog{} // Dog 自动满足 Speaker，不用显式声明 implements
    makeSound(s) // 汪汪
    s = Cat{}    // Cat 也是
    makeSound(s) // 喵喵
}

