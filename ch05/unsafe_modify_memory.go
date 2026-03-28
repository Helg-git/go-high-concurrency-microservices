package main
import (
    "unsafe"
)

import "unsafe"

// string -> []byte（零拷贝）
func stringToBytes(s string) []byte {
    // StringHeader 包含 Data 指针和 Len
    return unsafe.Slice(
        unsafe.StringData(s),
        len(s),
    )
}

// []byte -> string（零拷贝）
func bytesToString(b []byte) string {
    return unsafe.String(unsafe.SliceData(b), len(b))
}

