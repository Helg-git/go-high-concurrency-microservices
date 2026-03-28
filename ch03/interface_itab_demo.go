package main

type Writer interface {
    Write([]byte) (int, error)
}

type MyWriter struct{}
func (m MyWriter) Write(p []byte) (int, error) {
    return len(p), nil
}

func main() {
    var w Writer = MyWriter{} // 这里会生成一个 itab
    w.Write([]byte("hello"))  // 通过 itab 中的函数指针调用
}

