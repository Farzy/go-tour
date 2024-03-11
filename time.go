package main

import (
	"fmt"
	"go-tour/utils"
	"time"
)

func Time() {
	utils.Subtitle("Play with Time location")

	t := time.Now()
	times := []time.Time{
		t,
		t.Local(),
		t.UTC(),
	}

	for _, aTime := range times {
		fmt.Printf("Time: %s, Location: %s\n", aTime, aTime.Location())
		jsonTime, err := aTime.MarshalJSON()
		if err != nil {
			fmt.Println("  Error Marshaling this time as JSON:", err)
		} else {
			fmt.Printf("  JSON: %s\n", jsonTime)
		}
	}

	utils.Subtitle("Play with Ticker")

	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	done := make(chan bool)
	go func() {
		time.Sleep(3 * time.Second)
		done <- true
	}()
tickerLoop:
	for {
		select {
		case <-done:
			fmt.Println("Timer done!")
			break tickerLoop
		case t := <-ticker.C:
			fmt.Println("Current time: ", t)
		}
	}

	utils.Subtitle("Play with Ticker and Timer")

	ticker2 := time.NewTicker(250 * time.Millisecond)
	defer ticker2.Stop()
	timer := time.NewTimer(3 * time.Second)
tickerLoop2:
	for {
		select {
		case <-timer.C:
			fmt.Println("Timer done!")
			break tickerLoop2
		case t := <-ticker2.C:
			fmt.Println("Current time: ", t)
		}
	}
}
