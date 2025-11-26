package main

import (
	"fmt"
	"math/rand"
	"os"
	"runtime"
	"runtime/pprof"
	"time"
)

type Message struct {
	str  string
	wait chan bool
}

func main() {
	file, err := os.Create("memory_profile.prof")
	if err != nil {
		panic("failed to create profile file")
	}

	start := time.Now()
	results := Google("test")
	fmt.Println(results)
	fmt.Println(time.Since(start))

	quit := make(chan string)
	c := fanIn(boring("Ann", quit), boring("joe", quit))

	err = pprof.WriteHeapProfile(file)
	if err != nil {
		panic("failed to profile heap")
	}

	for {
		select {
		case msg := <-c:
			fmt.Println(msg.str)
		case <-quit:
			quit <- "see you!"
			return
		default:
			//Run GC to get accurate heap snapshot
			runtime.GC()
		}
	}

}

func fanIn(input1, input2 <-chan Message) <-chan Message {
	c := make(chan Message)
	go func() {
		for {
			select {
			case in1 := <-input1:
				c <- in1
			case in2 := <-input2:
				c <- in2
			}
		}
	}()
	return c
}

func boring(msg string, quit chan string) chan Message {
	c := make(chan Message)
	wait := make(chan bool)
	go func() {
		for i := rand.Intn(10); i > 0; i-- {
			c <- Message{str: fmt.Sprintf("%s %d", msg, i), wait: wait}
		}
		quit <- "Bye!"
		fmt.Printf("Joe says: %q\n", <-quit)
	}()

	return c
}
