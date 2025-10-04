package tools

import "github.com/google/uuid"

// GenerateUUID 生成 36 字节的 UUIDv4，如 “550e8400-e29b-41d4-a716-446655440000”
func GenerateUUID() string {
	return uuid.New().String()
}
