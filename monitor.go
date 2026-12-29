package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

func isSuccess(statusCode int) bool {
	return statusCode >= 200 && statusCode <= 299
}

func check(url string, isUp *bool, message *string) {
	res, err := http.Get(url)

	*isUp = err == nil && isSuccess(res.StatusCode)
	if err != nil {
		fmt.Printf("Error while executing GET %s:\n%v\n", url, err.Error())
		*message = err.Error()
	} else {
		defer res.Body.Close()

		fmt.Printf("GET %s -> HTTP %d\n", url, res.StatusCode)
		*message = fmt.Sprintf("GET %s -> HTTP %s", url, res.Status)
	}
}

// NOTE: doing this with references is definitely not the ideal way but
// this system is not load-bearing in any way
func Monitor(isUp *bool, message *string) {
	url, success := os.LookupEnv("MONITOR_URL")
	if !success {
		log.Fatal("No value specified for MONITOR_URL, exiting")
	}

	intervalStr := GetEnvOrDefault("MONITOR_CHECK_INTERVAL", "5")
	interval, err := strconv.Atoi(intervalStr)
	if err != nil {
		log.Fatalf("Unable to parse provided value for MONITOR_CHECK_INTERVAL (%s)", intervalStr)
	}

	for {
		check(url, isUp, message)
		time.Sleep(time.Duration(interval) * time.Second)
	}
}
