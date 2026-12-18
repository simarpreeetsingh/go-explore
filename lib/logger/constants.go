package logger

const (
	DefaultMaxFileSizeBytes = 10 << 20 // 10MiB
	DefaultFileNamePrefix   = "log"
)

const (
	ResetLogColour        = "\033[0m"
	GrayLogColour         = "\033[90m"
	AmberLogColour        = "\033[33m"
	BrightYellowLogColour = "\033[93m"
	BrightGreenLogColour  = "\033[92m"
	BrightRedLogColour    = "\033[91m"
	DeepRedLogColour      = "\033[31m"
	DeepBlueLogColour     = "\033[34m"
)

// Log levels
const (
	LogLevelFatal = 6
	LogLevelError = 5
	LogLevelWarn  = 4
	LogLevelInfo  = 3
	LogLevelDebug = 2
	LogLevelTrace = 1
)

// Log level labels
const (
	LogLevelWriteLabel = "WRITE"

	LogLevelFatalLabel = "FATAL"
	LogLevelErrorLabel = "ERROR"
	LogLevelWarnLabel  = "WARN"
	LogLevelInfoLabel  = "INFO"
	LogLevelDebugLabel = "DEBUG"
	LogLevelTraceLabel = "TRACE"
)
