package utils

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
)

func CalcFileHashAndSizeFromReader(reader io.Reader) (string, int64, error) {
	hash := md5.New()
	written, err := io.Copy(hash, reader)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(hash.Sum(nil)), written, nil
}

func ValidateFileName(fileName string) error {
	if fileName == "" {
		return errors.New("file name is required")
	}

	// Check file name length (most file systems support up to 255 characters)
	if len(fileName) > 255 {
		return errors.New("file name too long, maximum 255 characters allowed")
	}

	// Check for minimum length
	if len(fileName) < 1 {
		return errors.New("file name cannot be empty")
	}

	// Check for invalid characters (Windows and Unix reserved characters)
	invalidChars := []string{"\\", "/", ":", "*", "?", "\"", "<", ">", "|", "\x00", "\t", "\n", "\r"}
	for _, char := range invalidChars {
		if strings.Contains(fileName, char) {
			return errors.New("file name contains invalid characters: " + char)
		}
	}

	// Check for control characters (ASCII 0-31)
	for _, r := range fileName {
		if r < 32 {
			return errors.New("file name contains control characters")
		}
	}

	// Check if file name starts or ends with space/dot
	if len(fileName) > 0 {
		if fileName[0] == '.' || fileName[0] == ' ' {
			return errors.New("file name cannot start with dot or space")
		}
		if fileName[len(fileName)-1] == '.' || fileName[len(fileName)-1] == ' ' {
			return errors.New("file name cannot end with dot or space")
		}
	}

	// Check for Windows reserved names (case insensitive)
	reservedNames := []string{
		"CON", "PRN", "AUX", "NUL",
		"COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
		"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9",
	}

	// Extract base name without extension for reserved name check
	baseName := fileName
	if dotIndex := strings.LastIndex(fileName, "."); dotIndex > 0 {
		baseName = fileName[:dotIndex]
	}

	for _, reserved := range reservedNames {
		if strings.EqualFold(baseName, reserved) {
			return errors.New("file name uses reserved system name: " + reserved)
		}
	}

	// Check for consecutive dots (can cause issues in some systems)
	if strings.Contains(fileName, "..") {
		return errors.New("file name cannot contain consecutive dots")
	}

	// Check for only dots
	if strings.Trim(fileName, ".") == "" {
		return errors.New("file name cannot consist only of dots")
	}

	// Check for Unicode normalization issues (basic check)
	if strings.Contains(fileName, "\u200B") || strings.Contains(fileName, "\u200C") || strings.Contains(fileName, "\u200D") {
		return errors.New("file name contains invisible Unicode characters")
	}

	return nil
}

func GetFileExt(fileName string, removeDot bool) string {
	if removeDot {
		return strings.TrimPrefix(strings.ToLower(filepath.Ext(fileName)), ".")
	}
	return strings.ToLower(filepath.Ext(fileName))
}

func ByteSizeToHumanReadable(byteSize int64) string {
	const unit = 1024
	if byteSize < unit {
		return fmt.Sprintf("%d B", byteSize)
	}
	div, exp := int64(unit), 0
	for n := byteSize / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(byteSize)/float64(div), "KMGTPE"[exp])
}

func HumanReadableToByteSize(humanReadable string) (int64, error) {
	// Trim any whitespace and split into value and unit parts
	humanReadable = strings.TrimSpace(humanReadable)
	parts := strings.Fields(humanReadable)
	if len(parts) != 2 {
		return 0, errors.New("invalid human readable format")
	}

	// Parse the numeric value
	value, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return 0, errors.New("invalid numeric value")
	}

	// Convert unit to uppercase for matching
	unit := strings.ToUpper(parts[1])

	// Handle B (bytes) unit specially
	if unit == "B" {
		return int64(value), nil
	}

	// Get the multiplier based on unit prefix
	multiplier := int64(1)
	switch unit[0] {
	case 'K':
		multiplier = 1024
	case 'M':
		multiplier = 1024 * 1024
	case 'G':
		multiplier = 1024 * 1024 * 1024
	case 'T':
		multiplier = 1024 * 1024 * 1024 * 1024
	case 'P':
		multiplier = 1024 * 1024 * 1024 * 1024 * 1024
	case 'E':
		multiplier = 1024 * 1024 * 1024 * 1024 * 1024 * 1024
	default:
		return 0, errors.New("invalid unit")
	}

	// Check if unit ends with B
	if !strings.HasSuffix(unit, "B") {
		return 0, errors.New("invalid unit format")
	}

	return int64(value * float64(multiplier)), nil
}
