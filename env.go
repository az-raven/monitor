package main

import "os"

func GetEnvOrDefault(variable string, defaultValue string) string {
	value, present := os.LookupEnv(variable)
	if !present {
		value = defaultValue
	}
	return value
}
