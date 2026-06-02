package main

import (
	"fmt"
	"connectrpc.com/connect"
)

func main() {
	fmt.Println("CodeOf(nil) =", connect.CodeOf(nil).String())
}
