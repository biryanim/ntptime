package main

import (
	"fmt"
	"github.com/biryanim/ntptime/pkg/ntptime"
	"os"
)

const hostName = "0.beevik-ntp.pool.ntp.org"

func main() {
	time, err := ntptime.GetHostTime(hostName)
	if err != nil {
		_, err = fmt.Fprintf(os.Stderr, "error: %s", err.Error())
		if err != nil {
			os.Exit(1)
		}
		os.Exit(1)
	}
	fmt.Println(time)
}
