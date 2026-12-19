package main

import (
	"fmt"
	"os"

	"github.com/simarpreeetsingh/go-explore/lib/linkedlist"
	"github.com/simarpreeetsingh/go-explore/lib/logger"
	"github.com/simarpreeetsingh/go-explore/lib/queue"
	"github.com/simarpreeetsingh/go-explore/lib/stack"
)

func main() {
	var processName string
	if exePath, err := os.Executable(); err != nil {
		processName = fmt.Sprintf("%s;arg[0]=%s;pid=%d;ppid=%d", exePath, os.Args[0], os.Getpid(), os.Getppid())
	} else {
		processName = fmt.Sprintf("arg[0]=%s;pid=%d;ppid=%d", os.Args[0], os.Getpid(), os.Getppid())
	}
	logger.ProcessIdentifier = processName
	l := logger.Init(logger.Config{WriteFileDirectory: "./"})
	defer logger.Close()
	l.Write(logger.LogDetails{
		Message: "Hi there", Data: map[string]interface{}{"key": "value"}, Tag: "main",
	})
	l.Fatal(logger.LogDetails{
		Message: "A fatal error occurred", Error: fmt.Errorf("an error occurred"), Tag: "main",
	})
	l.Debug(logger.LogDetails{
		Message: "What is this issue?", Data: map[string]interface{}{"key": "value"}, Tag: "main",
	})
	l.Info(logger.LogDetails{
		Message: "FYI", Data: map[string]interface{}{"key": "value"}, Tag: "main",
	})
	l.Write(logger.LogDetails{
		Message: "Another json in file", Data: map[string]interface{}{"cdz": "vwobeujwv"}, Tag: "main",
	})
	l.Write(logger.LogDetails{
		Message: "Jaykisan", Data: map[string]interface{}{"cfdsdz": "vujwv"}, Tag: "main",
	})
	l.Write(logger.LogDetails{
		Message: "Another file", Data: map[string]interface{}{"zopokptr": "zoo"}, Tag: "main",
	})
	linkedlist.Explore(nil)
	stack.Explore(nil)
	queue.Explore(nil)
}
