package main
import (
	"fmt"
	"time"
)
func printMsg(msg string, done chan bool) {
	fmt.Println(msg)
	done <- true
}

func slowPrintMsg(msg string, done chan bool) {
	fmt.Println(msg)
	time.Sleep(800 * time.Millisecond)
	done <- true
}
func main() {
	
	done := make(chan bool)
	go printMsg("Goroutine A",done)    
	go slowPrintMsg("Goroutine B",done)
	go printMsg("Goroutine C",done)
	<- done
    <- done
	<- done

}
