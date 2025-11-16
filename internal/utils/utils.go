package utils

import (
	"crypto/rand"
	"math/big"
	"regexp"
	"slices"

	"github.com/google/uuid"
)

func GenerateUUID() string {
	return uuid.New().String()
}

const base62Alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

var base = big.NewInt(62)

func GenerateShortUUID(length int) (string, error) {
	// each base62 character provides log2(62)=5.95 bits of randomness
	// total entropy = length * 5.95 bit
	// totalBits = length * 6 // approximately 6 bit per character, rounded up
	totalBits := length * 6 // approximately 6 bit per character, rounded up
	totalBytes := (totalBits + 7) / 8

	// generate random bytes
	b := make([]byte, totalBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	// convert to big integer
	n := new(big.Int).SetBytes(b)

	// Base62 encoding, keep length bits
	encoded := make([]byte, 0, length)
	for i := 0; i < length; i++ {
		mod := new(big.Int)
		n.DivMod(n, base, mod)
		encoded = append(encoded, base62Alphabet[int(mod.Int64())])
	}
	// reverse order
	for i, j := 0, length-1; i < j; i, j = i+1, j-1 {
		encoded[i], encoded[j] = encoded[j], encoded[i]
	}

	return string(encoded), nil
}

func IsMD5Hash(hash string) bool {
	return len(hash) == 32 && IsValidHex(hash)
}

func IsValidHex(s string) bool {
	return regexp.MustCompile(`^[0-9a-fA-F]+$`).MatchString(s)
}

func RemoveDuplicates[T comparable](slice []T) []T {
	seen := make(map[T]bool)
	result := make([]T, 0, len(slice))
	for _, v := range slice {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}

func Contains[T comparable](slice []T, item T) bool {
	return slices.Contains(slice, item)
}

func GetKeys[T comparable](m map[T]bool) []T {
	keys := make([]T, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func EqualLists[T comparable](list1 []T, list2 []T, unordered bool) bool {
	if len(list1) != len(list2) {
		return false
	}
	if unordered {
		counts := make(map[T]int)
		for _, v := range list1 {
			counts[v]++
		}
		for _, v := range list2 {
			counts[v]--
			if counts[v] < 0 {
				return false
			}
		}
		return true
	}
	return slices.Equal(list1, list2)
}
