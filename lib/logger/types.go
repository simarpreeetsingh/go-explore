package logger

import (
	"os"
	"sync"
)

type Initialised struct {
	isInitialised        bool
	mu                   sync.Mutex
	traceID              string
	maxFileSizeBytes     int64
	currentFileSizeBytes int64
	writeFileDirectory   string
	fileNamePrefix       string
	currentOpenLogFile   *os.File
	rotationCount        int
	processIdentifier    string
}

type Config struct {
	TraceID             string          // Trace id for each log intialisation. If not passed, will be auto-generated with prefix 'flbck-'.
	WriteFileDirectory  string          // Directory in which the log files are written. Its absence makes `Write` a noop, whereas its presence makes `Write` functional, irrespective of the log level.
	MaxFileSizeBytes    int64           // Maximum file size in bytes before rotation occurs. Default is 10MiB. -1 means no rotation. Meant only for `Write` receiver function.
	FileNamePrefix      string          // Prefix for log file names. Default is "log". Meant only for `Write` receiver function.
	SyncLogging         bool            // If true, each log entry will be dispatched/printed syncronously.
	ProcessIdentifier   string          // A unique identifier for the process, can be used to identify servers and their machines. The first value will persist across all the initialisations.
	CustomLogDispatcher func(LogOutput) // Function that will be called when a log is to be dispatched with a custom logic (CLS, broker, DB etc). The first value will persist across all the initialisations.
}

type LogDetails struct {
	Message string
	Tag     string
	Error   any
	Data    any
	level   string
}

type LogOutput struct {
	Message           string `json:"message,omitempty"`
	Level             string `json:"level,omitempty"`
	Tag               string `json:"tag,omitempty"`
	Error             any    `json:"error,omitempty"`
	Data              any    `json:"data,omitempty"`
	ProcessIdentifier string `json:"processIdentifier,omitempty"`
	TraceID           string `json:"traceID,omitempty"`
	Timestamp         string `json:"timestamp,omitempty"`
}

type LogEnv struct {
	logLevel           int
	disableConsoleLogs bool // If env var DISABLE_CONSOLE_LOGS=true, log entries will not be printed to the console.
}
