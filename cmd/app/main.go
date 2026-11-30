package main

import (
	"fmt"
	"log"
)

func main() {
	if err := run(); err != nil {
		panic("Application build error: " + err.Error())
	}
}

func run() error {
	fmt.Println("File-service is starting")
	log.Default().Println("Hello world")
	return nil
}
