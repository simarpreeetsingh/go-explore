package logger

func (l *Initialised) Fatal(logDetails LogDetails) {
	logDetails.level = LogLevelFatalLabel
	l.sendLogDetailsToPrinter(&logDetails, DeepRedLogColour)
}

func (l *Initialised) Error(logDetails LogDetails) {
	if envVars.logLevel > LogLevelError {
		return
	} else {
		logDetails.level = LogLevelErrorLabel
	}
	l.sendLogDetailsToPrinter(&logDetails, BrightRedLogColour)
}

func (l *Initialised) Warn(logDetails LogDetails) {
	if envVars.logLevel > LogLevelWarn {
		return
	} else {
		logDetails.level = LogLevelWarnLabel
	}
	l.sendLogDetailsToPrinter(&logDetails, BrightYellowLogColour)
}

func (l *Initialised) Info(logDetails LogDetails) {
	if envVars.logLevel > LogLevelInfo {
		return
	} else {
		logDetails.level = LogLevelInfoLabel
	}
	l.sendLogDetailsToPrinter(&logDetails, BrightGreenLogColour)
}

func (l *Initialised) Debug(logDetails LogDetails) {
	if envVars.logLevel > LogLevelDebug {
		return
	} else {
		logDetails.level = LogLevelDebugLabel
	}
	l.sendLogDetailsToPrinter(&logDetails, AmberLogColour)
}

func (l *Initialised) Trace(logDetails LogDetails) {
	if envVars.logLevel > LogLevelTrace {
		return
	} else {
		logDetails.level = LogLevelTraceLabel
	}
	l.sendLogDetailsToPrinter(&logDetails, DeepBlueLogColour)
}

func (l *Initialised) Write(logDetails LogDetails) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.isInitialised {
		panic("logger not initialised.")
	}
	if l.currentOpenLogFile == nil && l.rotateLogFile() != nil {
		return
	}

	logDetails.level = LogLevelWriteLabel
	newLineOutput := append(l.getLogByteOutput(&logDetails), []byte("\n")...)
	if int64(len(newLineOutput))+l.currentFileSizeBytes > l.maxFileSizeBytes { // What if the output is larger than the max file size? Should we write it to a new file or just skip it? For now, let's write it to a new file.
		l.rotateLogFile()
	}

	bytesWritten, writeErr := l.currentOpenLogFile.Write(newLineOutput) // TODO: make this async
	if writeErr != nil {
		// TODO: do something
	}
	l.currentFileSizeBytes += int64(bytesWritten)
}
