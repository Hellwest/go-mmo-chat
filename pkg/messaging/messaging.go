package messaging

import "fmt"

func Send(v ...interface{}) {
	fmt.Printf("Got message: %v\n", v)
}
