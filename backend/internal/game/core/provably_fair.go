package core

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
)

// GenerateServerSeed : Create a cryptographically secure 32-byte random hex string.
func GenerateServerSeed() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("generate random server seed failed: %w", err)
	}
	return hex.EncodeToString(bytes), nil
}

// HashServerSeed : Return the SHA-256 hex digest of a server seed to show players before betting.
func HashServerSeed(serverSeed string) string {
	sum := sha256.Sum256([]byte(serverSeed))
	return hex.EncodeToString(sum[:])
}

// ComputeDigest : Combine serverSeed, clientSeed, and nonce using HMAC-SHA256.
func ComputeDigest(serverSeed, clientSeed string, nonce int64) []byte {
	message := fmt.Sprintf("%s:%d", clientSeed, nonce)
	mac := hmac.New(sha256.New, []byte(serverSeed))
	mac.Write([]byte(message))
	return mac.Sum(nil)
}

// ComputeRandomFloat : Derive a deterministic float64 in [0.0, 1.0) from provably fair inputs.
func ComputeRandomFloat(serverSeed, clientSeed string, nonce int64) float64 {
	digest := ComputeDigest(serverSeed, clientSeed, nonce)
	// Read the first 8 bytes as an unsigned 64-bit integer
	num := binary.BigEndian.Uint64(digest[:8])
	// Divide by 2^64 (1 << 64 as float64) to normalize into [0.0, 1.0)
	const maxUint64PlusOne = 18446744073709551616.0
	return float64(num) / maxUint64PlusOne
}

// ComputeRandomInt : Derive a deterministic integer in [0, max) using a step index for multi-draw games.
func ComputeRandomInt(serverSeed, clientSeed string, nonce int64, step int, max int) int {
	stepClientSeed := fmt.Sprintf("%s:%d", clientSeed, step)
	digest := ComputeDigest(serverSeed, stepClientSeed, nonce)
	num := binary.BigEndian.Uint64(digest[:8])
	return int(num % uint64(max))
}
