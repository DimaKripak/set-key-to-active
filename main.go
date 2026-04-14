package main

import (
	"fmt"
	"time"
	"uart-go/uart"
)

func main() {
	fmt.Println("=== UPDATED 0x05 SendMark ===")

	u, err := uart.New("/dev/ttyS0")
	if err != nil {
		panic(err)
	}
	defer u.Close()

	time.Sleep(100 * time.Millisecond)

	fmt.Println("=== COMMAND 5 TEST ===")

	// пример: ключ 1 → активировать
	// 0x41 или 0x61 или 0x05
	cmd := byte(0x61)

	err = u.SendCommand5(0xC1, cmd)
	if err != nil {
		fmt.Println("ERROR:", err)
	} else {
		fmt.Println("SUCCESS")
	}
}
