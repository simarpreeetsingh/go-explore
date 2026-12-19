package logger

import (
	"fmt"
	"os"
	"strconv"
	"sync"
)

var envVars = sync.OnceValue(func() LogEnv {
	environmentVariables := LogEnv{
		logLevel:           getIntValue("LOG_LEVEL", LogLevelInfo),
		disableConsoleLogs: getValue("DISABLE_CONSOLE_LOGS", "false") == "true",
	}
	return environmentVariables
})()

func mustGetValue(varName string) string {
	if varName == "" {
		panic("`varName` cannot be empty")
	}
	val, isPresent := os.LookupEnv(varName)
	if !isPresent {
		panic(fmt.Sprintf("env variable `%s` not set", val))
	}

	return val
}

func getIntValue(varName string, defaultValue int) int {
	val := getValue(varName, "")
	intVal, _ := strconv.Atoi(val) // TODO: Check if I need to handle the error here or not
	if intVal == 0 {
		return defaultValue
	}

	return intVal
}

func getValue(varName string, defaultValue string) string {
	if varName == "" {
		panic("`varName` cannot be empty")
	}
	val, isPresent := os.LookupEnv(varName)
	if !isPresent {
		return defaultValue
	}
	return val
}
