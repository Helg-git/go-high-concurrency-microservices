package main

// 编译器在每个函数入口自动插入的检查逻辑（伪代码）
func someFunction() {
    // 检查：当前栈指针 - 需要的空间 < 栈警戒线？
    // 如果不够，触发栈扩容（stackgrow）
    // ... 你的业务代码 ...
}

