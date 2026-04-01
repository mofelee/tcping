package main

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: tcping <host> <port>\n")
		os.Exit(1)
	}

	host := os.Args[1]
	port := os.Args[2]

	if _, err := strconv.Atoi(port); err != nil {
		fmt.Fprintf(os.Stderr, "Invalid port: %s\n", port)
		os.Exit(1)
	}

	address := net.JoinHostPort(host, port)
	fmt.Printf("TCP PING %s\n\n", address)

	var rtts []time.Duration
	seq := 1

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	go func() {
		for range ticker.C {
			rtt, err := tcping(address)
			if err != nil {
				fmt.Printf("seq=%d  timeout or error: %v\n", seq, err)
			} else {
				rtts = append(rtts, rtt)
				fmt.Printf("seq=%d  time=%.3f ms\n", seq, float64(rtt.Microseconds())/1000.0)
			}
			seq++
		}
	}()

	<-sig
	ticker.Stop()

	fmt.Printf("\n--- %s TCP ping statistics ---\n", address)
	fmt.Printf("%d packets transmitted, %d received\n", seq-1, len(rtts))

	if len(rtts) > 0 {
		var total time.Duration
		min, max := rtts[0], rtts[0]
		for _, rtt := range rtts {
			total += rtt
			if rtt < min {
				min = rtt
			}
			if rtt > max {
				max = rtt
			}
		}
		avg := total / time.Duration(len(rtts))
		fmt.Printf("rtt min/avg/max = %.3f/%.3f/%.3f ms\n",
			float64(min.Microseconds())/1000.0,
			float64(avg.Microseconds())/1000.0,
			float64(max.Microseconds())/1000.0,
		)
	}
}

func tcping(address string) (time.Duration, error) {
	start := time.Now()
	conn, err := net.DialTimeout("tcp", address, 5*time.Second)
	if err != nil {
		return 0, err
	}
	conn.Close()
	return time.Since(start), nil
}
