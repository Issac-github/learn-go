package util

import (
	"crypto/rand"
	"fmt"
	"slices"
	"strings"
	"time"
)

func NewUUID() (string, error) {
	bytes := make([]byte, 16)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	// 设置 UUID v4 的版本与变体
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80

	return fmt.Sprintf(
		"%x-%x-%x-%x-%x",
		bytes[0:4],
		bytes[4:6],
		bytes[6:8],
		bytes[8:10],
		bytes[10:16],
	), nil
}

func GenerateTaskId() (string, error) {
	return NewUUID()
}

func GenerateTaskTime() int64 {
	return time.Now().UnixMilli()
}

func ValidatePriority(value int) bool {
	numbers := []int{1, 2, 3}
	return slices.Contains(numbers, value)
}

func ValidateTitle(value string) bool {
	return strings.TrimSpace(value) != ""
}
