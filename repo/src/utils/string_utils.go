package utils

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"math/rand"
	"time"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

func GenerateRandomString(length int) string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = chars[rand.Intn(len(chars))]
	}
	return string(result)
}

func GenerateRandomNumber(length int) string {
	const chars = "0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = chars[rand.Intn(len(chars))]
	}
	return string(result)
}

func MD5Hash(str string) string {
	hash := md5.Sum([]byte(str))
	return hex.EncodeToString(hash[:])
}

func GenerateOrderNo() string {
	now := time.Now()
	return fmt.Sprintf("%s%s%s", now.Format("20060102150405"), GenerateRandomString(4), GenerateRandomNumber(4))
}

func GenerateSKU() string {
	now := time.Now()
	return fmt.Sprintf("SKU%s%s", now.Format("20060102"), GenerateRandomNumber(6))
}

func GenerateBatchCode(prefix string) string {
	now := time.Now()
	return fmt.Sprintf("%s%s%s", prefix, now.Format("20060102"), GenerateRandomNumber(4))
}

func MaskPhone(phone string) string {
	if len(phone) != 11 {
		return phone
	}
	return phone[:3] + "****" + phone[7:]
}

func MaskEmail(email string) string {
	parts := Split(email, "@")
	if len(parts) != 2 {
		return email
	}
	username := parts[0]
	if len(username) <= 2 {
		return email
	}
	return username[:2] + "***@" + parts[1]
}

func Split(s string, sep string) []string {
	result := []string{}
	current := ""
	for _, c := range s {
		if string(c) == sep {
			result = append(result, current)
			current = ""
		} else {
			current += string(c)
		}
	}
	result = append(result, current)
	return result
}

func InSlice(item string, slice []string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func RemoveDuplicates(slice []string) []string {
	seen := make(map[string]bool)
	result := []string{}
	for _, item := range slice {
		if !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}
	return result
}

func Chunk(slice []string, size int) [][]string {
	if size <= 0 {
		return [][]string{slice}
	}
	length := len(slice)
	chunks := make([][]string, 0, (length+size-1)/size)
	for i := 0; i < length; i += size {
		end := i + size
		if end > length {
			end = length
		}
		chunks = append(chunks, slice[i:end])
	}
	return chunks
}

func ReverseSlice(slice []string) []string {
	result := make([]string, len(slice))
	for i, j := 0, len(slice)-1; j >= 0; i, j = i+1, j-1 {
		result[i] = slice[j]
	}
	return result
}
