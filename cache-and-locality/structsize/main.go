package main

import (
	"fmt"
	"unsafe"
)

type loose struct {
	active bool  // 1バイト
	id     int64 // 8バイト
	level  int8  // 1バイト
}

type tight struct {
	id     int64
	active bool
	level  int8
}

func main() {
	var l loose
	var t tight
	fmt.Println("loose:", unsafe.Sizeof(l), "bytes")
	fmt.Println("  active", unsafe.Offsetof(l.active), " id", unsafe.Offsetof(l.id), " level", unsafe.Offsetof(l.level))
	fmt.Println("tight:", unsafe.Sizeof(t), "bytes")
	fmt.Println("  id", unsafe.Offsetof(t.id), " active", unsafe.Offsetof(t.active), " level", unsafe.Offsetof(t.level))
}
