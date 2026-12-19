package logger

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var (
	consolePrinterChannel = make(chan struct {
		outputColour string
		logDetails   *LogDetails
		logger       *Initialised
	}, 1000)
	logDispatcherChannel        = make(chan LogOutput, 1000)
	startConsolePrinterOnce     sync.Once
	waitForPrinterToDrain       = make(chan struct{})
	waitForLogDispatcherToDrain = make(chan struct{})
	CustomLogDispatcher         func(LogOutput) // Function that will be called when a log is to be dispatched with a custom logic (CLS, broker, DB etc).
	ProcessIdentifier           string          // A unique identifier for the process, can be used to identify servers and their machines. The first value will persist across all the initialisations.
)

func Init(config Config) *Initialised {
	l := &Initialised{}
	l.normaliseConfig(&config)

	l.traceID = config.TraceID
	l.fileNamePrefix = config.FileNamePrefix
	l.maxFileSizeBytes = config.MaxFileSizeBytes
	l.writeFileDirectory = config.WriteFileDirectory
	l.isInitialised = true

	startConsolePrinterOnce.Do(func() {
		go consumePrinterChannel()
		if CustomLogDispatcher != nil {
			go consumeLogDispatcherChannel()
		}
	})

	return l
}

// Close the buffered log channels.
func Close() {
	close(consolePrinterChannel)
	<-waitForPrinterToDrain // Wait for the printer channel to drain

	if CustomLogDispatcher != nil {
		close(logDispatcherChannel)
		<-waitForLogDispatcherToDrain // Wait for the log dispatcher channel to drain
	}
}

// Loads default for absent values in the config, panics in case something mandatory is missing.
func (l *Initialised) normaliseConfig(lc *Config) {
	if lc.TraceID == "" {
		lc.TraceID = "flbck-" + rand.Text()
	}
	if lc.WriteFileDirectory != "" {
		fileInfo, statErr := os.Stat(lc.WriteFileDirectory)
		if statErr != nil {
			panic(statErr)
		}
		if !fileInfo.IsDir() {
			panic(ERROR_PATH_NOT_A_DIRECTORY)
		}
		if lc.MaxFileSizeBytes == 0 {
			lc.MaxFileSizeBytes = DefaultMaxFileSizeBytes
		}
		if lc.FileNamePrefix == "" {
			lc.FileNamePrefix = DefaultFileNamePrefix
		}
	}
}

func (l *Initialised) rotateLogFile() error {
	if l.fileNamePrefix == "" {
		l.fileNamePrefix = DefaultFileNamePrefix
	}
	if l.writeFileDirectory == "" {
		return fmt.Errorf("write file directory is not set")
	}
	if l.currentOpenLogFile != nil {
		l.currentOpenLogFile.Close()
		l.currentOpenLogFile, l.currentFileSizeBytes = nil, 0
	}
	for true {
		l.rotationCount++
		fileName := fmt.Sprintf("%s-%s-%d.jsonl", l.fileNamePrefix, l.traceID, l.rotationCount)
		filePath := filepath.Join(l.writeFileDirectory, fileName)
		file, err := os.OpenFile(filePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0666) // Atomic check for file existence - creates if doesn't exist, errors if it does.
		if err != nil {
			if os.IsExist(err) {
				// I think there should be a mutex lock here or in the callee to avoid race conditions. Let me test and see what happens. Empty files would get rotated.
				continue
			}
			// Do something.
		}
		l.currentOpenLogFile = file
		break
	}

	return nil
}

func (l *Initialised) getLogOutput(logDetails *LogDetails) LogOutput {
	// TODO: Check if there is a need to escape new lines (\n) in the log output for better parsing and searching.
	logOutput := LogOutput{
		TraceID:           l.traceID,
		Tag:               logDetails.Tag,
		Data:              logDetails.Data,
		Error:             logDetails.Error,
		Message:           logDetails.Message,
		Level:             logDetails.level,
		Timestamp:         time.Now().Format(time.RFC3339Nano),
		ProcessIdentifier: ProcessIdentifier,
	}
	return logOutput
}

func (l *Initialised) getLogByteOutput(logDetails *LogDetails) []byte {
	// TODO: Check if there is a need to escape new lines (\n) in the log output for better parsing and searching.
	logOutput := l.getLogOutput(logDetails)
	jsonBytes, err := json.Marshal(logOutput)
	if err != nil {
		panic(err) // This should never happen, but if it does, we want to know about it.
	}
	return jsonBytes
}

func (l *Initialised) sendLogDetailsToPrinter(logDetails *LogDetails, outputColour string) {
	if envVars.disableConsoleLogs {
		return
	}
	consolePrinterChannel <- struct {
		outputColour string
		logDetails   *LogDetails
		logger       *Initialised
	}{
		logger:       l,
		logDetails:   logDetails,
		outputColour: outputColour,
	}
}

func consumePrinterChannel() {
	for msg := range consolePrinterChannel {
		outputColour, logDetails, logger := msg.outputColour, msg.logDetails, msg.logger
		printColouredConsoleOutput(outputColour, logger.getLogByteOutput(logDetails))
	}
	close(waitForPrinterToDrain) // Wait for the channel to be closed before exiting the goroutine.
}

func consumeLogDispatcherChannel() {
	for msg := range logDispatcherChannel {
		CustomLogDispatcher(msg)
	}
	close(waitForLogDispatcherToDrain) // Wait for the channel to be closed before exiting the goroutine.
}

func printColouredConsoleOutput(colourCode string, logOutput []byte) {
	if colourCode == "" {
		colourCode = GrayLogColour
	}
	colouredConsoleOutput := append([]byte(colourCode), logOutput...)
	colouredConsoleOutput = append(colouredConsoleOutput, []byte(ResetLogColour)...)
	fmt.Println(string(colouredConsoleOutput))
}
