package main

import (
	"encoding/hex"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"perry-go/wininput"
	"perry-go/wininput/reader"
	"perry-go/wininput/sender"
)

func main() {
	inputReader, err := reader.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to start raw input reader: %v\n", err)
		os.Exit(1)
	}

	inputSender := sender.New()

	fmt.Println("raw input reader started; press Ctrl+C to stop")
	fmt.Println("the app will send a test key (E) in 3 seconds...")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	// Example: Send a key event after 3 seconds
	go func() {
		time.Sleep(3 * time.Second)
		fmt.Println("sending test key: E (keydown)")
		inputSender.InputChannel() <- wininput.NewKeyInputEvent(wininput.KeyE, true, false)
		time.Sleep(50 * time.Millisecond)
		fmt.Println("sending test key: E (keyup)")
		inputSender.InputChannel() <- wininput.NewKeyInputEvent(wininput.KeyE, false, false)
	}()

	eventDone := make(chan struct{})
	go func() {
		defer close(eventDone)
		for event := range inputReader.Events() {
			fmt.Printf("raw data size=%d hex=%s\n", len(event.RawData), hex.EncodeToString(event.RawData))
			fmt.Printf("keyboard key=%s scancode=0x%02X virtualkey=0x%02X keydown=%t extended=%t device=%d\n",
				event.Key.String(),
				event.Scancode,
				event.VirtualKey,
				event.KeyDown,
				event.Extended,
				event.Device,
			)
		}
	}()

	<-sigCh

	if err := inputReader.Stop(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to stop raw input reader: %v\n", err)
	}
	inputSender.Stop()

	<-eventDone
}
