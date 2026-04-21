package main

import (
	"fmt"
	"time"
)

func or(channels ...<-chan interface{}) <-chan interface{} {
	switch len(channels) {
	case 0:
		return nil
	case 1:
		return channels[0]
	}

	orDone := make(chan interface{})

	go func() {
		defer close(orDone)

		switch len(channels) {
		case 2:
			select {
			case <-channels[0]:
			case <-channels[1]:
			}
		default:
			select {
			case <-channels[0]:
			case <-channels[1]:
			case <-channels[2]:
			case <-or(append(channels[3:], orDone)...):
			}
		}
	}()

	return orDone
}

func sig(after time.Duration) <-chan interface{} {
	c := make(chan interface{})
	go func() {
		defer close(c)
		time.Sleep(after)
	}()
	return c
}

func main() {
	start := time.Now()

	<-or(
		sig(2*time.Hour),
		sig(5*time.Minute),
		sig(1*time.Second),
		sig(1*time.Hour),
		sig(1*time.Minute),
	)

	fmt.Printf("done after %v\n", time.Since(start))

	fmt.Println("\nTest 1: Multiple short channels")
	start = time.Now()
	<-or(
		sig(100*time.Millisecond),
		sig(200*time.Millisecond),
		sig(50*time.Millisecond),
	)
	fmt.Printf("done after %v (expected ~50ms)\n", time.Since(start))

	fmt.Println("\nTest 2: Single channel")
	start = time.Now()
	<-or(sig(100 * time.Millisecond))
	fmt.Printf("done after %v (expected ~100ms)\n", time.Since(start))

	fmt.Println("\nTest 3: Already closed channel")
	closedChan := make(chan interface{})
	close(closedChan)
	start = time.Now()
	<-or(
		closedChan,
		sig(1*time.Second),
	)
	fmt.Printf("done after %v (expected ~0ms)\n", time.Since(start))
}
