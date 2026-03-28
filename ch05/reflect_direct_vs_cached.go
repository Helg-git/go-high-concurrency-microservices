package main
import (
    "reflect"
)

// 直接访问
func directAccess(u User) int {
    return u.Age
}

// 反射访问
func reflectAccess(i interface{}) int {
    v := reflect.ValueOf(i)
    return int(v.FieldByName("Age").Int())
}

// 反射 + 缓存 FieldIndex（优化版）
var ageFieldIndex int // 全局缓存

func reflectCachedAccess(i interface{}) int {
    v := reflect.ValueOf(i)
    return int(v.Field(ageFieldIndex).Int())
}

