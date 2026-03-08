package main

import (
	"fmt"
	"sync"
	"time"
)

/*
What are goroutines?
A goroutine is a lightweight thread managed by Go runtime
e.g. go f()
the above executes f() concurrently with the rest of the program
goroutines are much cheaper than os threads
the go scheduler multiplexes goroutines

OS threads by default have a fixed stack whereas goroutines start off small and grow dynamically
OS threads; switching between them involves many things (expensive) whereas goroutines are MULTIPLEXED into smaller number of OS threads

What is multiplexing? -> in essence a technique where many "things" share a smaller number of "things" without needing 1:1 mapping
Analogy: 100 customers waiting to pay but only 4 cashiers

Goroutines use channels and shared memory
Goroutines share the same address space (heap) so data races are possible
-> goroutines access the same data throughout...can modify the same data and read the updated data
-> with this in mind we need to be careful with concurrent access (race conditions)
Go provides channels and sync primitives (sync.Mutex and sync.Atomic) to coordiinate safe access

Goroutine lifecyle
1. created - when go keyword is used
2. runnable - ready to run, waiting for CPU
3. running- scheduled an OS thread
4. waiting/blocked - waiting on I/O, channel, sleep, mutex, etcc
5. dead - function completes


sync.WaitGroup
used to wait for a group of goroutines to finish executing before continuing
similar to a tracker that manages goroutines (does not include main goroutine only ones that are explicitly added)
methods: add(n), done(), wait()
add(n) -> increaes the counter (# of goroutines to wait for)
done() -> decreaes the counter when a goroutine finishes
wait() -> block until the counter becomes 0

when a goroutine calls wg.Wait()...it stops and waits for other goroutines to finish then it continues itself



how do goroutines communicate? -> via channels
syntax: make(chan TYPE)


*/

func main() {
	name := "joules"
	fmt.Printf("%s\n", name)

	var wg sync.WaitGroup
	wg.Add(1) //is expecting 1 done()
	go func() {
		time.Sleep(2 * time.Second)
		wg.Done() // done() detected counter is now 0

	}()

	fmt.Println("Waiting")
	wg.Wait() //execution of main goroutine halts until counter is 0
	fmt.Println("Finished")

	wg.Add(2) //expects 2 done()
	go func() {
		defer wg.Done() //1
		fmt.Println("Worker 1 is done")
	}()

	go func() {
		defer wg.Done() //2
		fmt.Println("Worker 2 is done")
	}()

	wg.Wait() //main goroutine waits until 2
	fmt.Println("Main continues")

}
