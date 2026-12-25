package main

import (
	"encoding/binary"
	"fmt"
	"unsafe"
)

func main() {
	var n uint32 = 0x12345678

	le := make([]byte, 4)
	be := make([]byte, 4)
	binary.LittleEndian.PutUint32(le, n)
	binary.BigEndian.PutUint32(be, n)
	fmt.Printf("LittleEndian : % x\n", le)
	fmt.Printf("BigEndian    : % x\n", be)

	native := (*[4]byte)(unsafe.Pointer(&n))
	fmt.Printf("このCPUの並び: % x\n", native[:])
}
