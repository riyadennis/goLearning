package main

import (
	"fmt"
	"time"

	"syreclabs.com/go/faker"
)

var (
	Web   = fakeSearch("Web")
	Video = fakeSearch("Video")
	Image = fakeSearch("Image")
)

type Result struct {
	Text  string
	Index int
	Kind  string
}
type Search func(query string) Result

func Google(query string) []Result {
	c := make(chan Result)

	go func() {
		c <- Web(query)
	}()
	go func() {
		c <- Video(query)
	}()
	go func() {
		c <- Image(query)
	}()
	var results []Result
	timeOut := time.After(80 * time.Millisecond)

	for i := 0; i < 3; i++ {
		select {
		case result := <-c:
			results = append(results, result)
		case <-timeOut:
			fmt.Println("timed out")
			return results
		}
	}

	return results
}

func fakeSearch(kind string) Search {
	return func(query string) Result {
		time.Sleep(1 * time.Millisecond)
		faker.RandomString(100)
		return Result{
			Text:  faker.RandomString(100),
			Index: faker.RandomInt(100, 100000),
			Kind:  kind,
		}
	}
}
