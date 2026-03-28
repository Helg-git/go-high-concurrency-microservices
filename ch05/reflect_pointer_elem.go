package main
import (
    "reflect"
)

func describeStruct(i interface{}) {
    v := reflect.ValueOf(i)
    // 如果是指针，取它指向的值
    if v.Kind() == reflect.Ptr {
        v = v.Elem()
    }
    t := v.Type()
    // 后面照常遍历
}

