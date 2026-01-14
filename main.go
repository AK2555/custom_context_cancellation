package main

import (
	"context"
	"fmt"
	"time"
)

func main(){
	fmt.Println("Hello World!")
	
   // 1. Context with cancellation
	ctx,cancel := context.WithCancel(context.Background())
	go workWithCancel(ctx)
	time.Sleep(1 * time.Second)
	cancel() // Manually cancel the context
	time.Sleep(100 * time.Millisecond)  // Wait for goroutine to exit

   // 2. Context with timeout
	ctx,cancel = context.WithTimeout(context.Background(),2*time.Second)
	defer cancel()
	go workWithTimeout(ctx)
	<- ctx.Done()
	fmt.Println("Main: Timeout context done, reason:",ctx.Err())

   // 3. Context with deadline
    deadline := time.Now().Add(1 * time.Second)
	ctx, cancel = context.WithDeadline(context.Background(),deadline)
	defer cancel()
	go workWithDeadline(ctx)
	<- ctx.Done()
	fmt.Println("Main: Deadline context done, reason:",ctx.Err())
}

func workWithCancel(ctx context.Context){
	for{
		select {
		case <-ctx.Done():
			fmt.Println("workWithCancel: Stopped because:",ctx.Err())
			return
		default:
			fmt.Println("workWithCancel: Working...")
			time.Sleep(200 * time.Microsecond)	
		}
	}
}

func workWithTimeout(ctx context.Context){
	for{
		select {
		case <-ctx.Done():
			fmt.Println("workWithTimeout: Stopped because:",ctx.Err())
			return
		default:
			fmt.Println("workWithTimeout: Working...")
			time.Sleep(200 * time.Microsecond)	
			
		}
	}
}

func workWithDeadline(ctx context.Context){
	for{
		select{
		case <- ctx.Done():
			fmt.Println("workWithDeadline: Stopped because:",ctx.Err())
			return
		default:
			fmt.Println("workWithDeadline: Working...")
			time.Sleep(200 * time.Millisecond)	
		}
	}
}