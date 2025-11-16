package config

type LoggerConfig struct {
	// Log file directory
	FileDir string `toml:"fileDir"`
	// Maximum size in megabytes of the log file before it gets rotated
	MaxSize int `toml:"maxSize"`
	// Maximum number of old log files to retain
	MaxBackups int `toml:"maxBackups"`
	// Maximum number of days to retain old log files
	MaxAge int `toml:"maxAge"`
	// Whether to compress old log files
	Compress bool `toml:"compress"`
	// Minimum logging level
	Level string `toml:"level"`
	// Whether to also log to console
	EnableConsole bool `toml:"enableConsole"`
	//
	AppName string `toml:"appName"`
	// Console encoder config
	ConsoleEncoderConfig string `toml:"consoleEncoderConfig"`
	//
	CallerSkip int `toml:"callerSkip"`
}

// DefaultConfig returns the default logging configuration
func DefaultConfig() LoggerConfig {
	return LoggerConfig{
		FileDir:              "logs",
		MaxSize:              100,    // 100 MB
		MaxBackups:           30,     // keep 30 old files
		MaxAge:               30,     // 30 days
		Compress:             true,   // compress old files
		Level:                "info", // default log level
		EnableConsole:        true,   // enable console logging in development
		AppName:              "agent-storage-g",
		ConsoleEncoderConfig: "development",
		CallerSkip:           0,
	}
}
