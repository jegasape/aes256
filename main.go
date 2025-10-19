package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	mtrand "math/rand"
)

func encrypt(plainText, key []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	cipherText := gcm.Seal(nonce, nonce, plainText, nil)
	return hex.EncodeToString(cipherText), nil
}

func main() {
	const v = 24
	key := []byte{}
	for range v {
		key = append(key, byte(mtrand.Intn(v)))
	}

	plainText := []byte("uppsp...")

	encrypted, err := encrypt(plainText, key)
	if err != nil {
		panic(err)
	}

	fmt.Printf("encrypted: %v\n", encrypted)
}
