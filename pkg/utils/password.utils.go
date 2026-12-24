package utils

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argon2Time    uint32 = 2
	argon2Memory  uint32 = 19 * 1024
	argon2Threads uint8  = 1
	keyLength     uint32 = 32
	saltLength           = 16
)

func HashPassword(password string) (string, error) {

	saltBytes, err := generateSalt()
	if err != nil {
		return "", err
	}

	hashBytes := deriveHash(password, saltBytes, argon2Time, argon2Memory, argon2Threads)

	saltString := base64.RawStdEncoding.EncodeToString(saltBytes)
	hashString := base64.RawStdEncoding.EncodeToString(hashBytes)

	return fmt.Sprintf("argon2id$%d$%d$%d$%s$%s", argon2Time, argon2Memory, argon2Threads, saltString, hashString), nil
}

func CheckPassword(password string, storedCompleteHash string) error {
	parts := strings.Split(storedCompleteHash, "$")
	if len(parts) != 6 {
		return errors.New("Invalid password hash")
	}

	if parts[0] != "argon2id" {
		return errors.New("Invalid password hash")
	}

	convertedTime, err := strconv.ParseUint(parts[1], 10, 32)
	if err != nil {
		return err
	}

	convertedMemory, err := strconv.ParseUint(parts[2], 10, 32)
	if err != nil {
		return err
	}

	convertedThreads, err := strconv.ParseUint(parts[3], 10, 8)
	if err != nil {
		return err
	}

	recoveredTime := uint32(convertedTime)
	recoveredMemory := uint32(convertedMemory)
	recoveredThreads := uint8(convertedThreads)

	if err := validateArgon2Params(recoveredTime, recoveredMemory, recoveredThreads); err != nil {
		return err
	}

	recoveredSalt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return err
	}

	recoveredHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return err
	}

	if len(recoveredSalt) != 16 {
		return errors.New("Tamanho do salt inválido")
	}

	if len(recoveredHash) != 32 {
		return errors.New("Tamanho do hash inválido")
	}

	derivateHash := deriveHash(password, recoveredSalt, recoveredTime, recoveredMemory, recoveredThreads)

	if subtle.ConstantTimeCompare(derivateHash, recoveredHash) != 1 {
		return errors.New("Senha incorreta")
	}

	return nil
}

func generateSalt() ([]byte, error) {
	salt := make([]byte, saltLength)

	_, err := rand.Read(salt)
	if err != nil {
		return nil, err
	}

	return salt, nil
}

func deriveHash(Password string, salt []byte, time uint32, memory uint32, threads uint8) []byte {
	return argon2.IDKey(
		[]byte(Password),
		salt,
		time,
		memory,
		threads,
		keyLength,
	)
}

func validateArgon2Params(timeCost, memoryCost uint32, parallelism uint8) error {
	if timeCost != argon2Time {
		return errors.New("Parâmetro time inválido")
	}

	if memoryCost != argon2Memory {
		return errors.New("Parâmetro memory inválido")
	}

	if parallelism != argon2Threads {
		return errors.New("Parâmetro threads inválido")
	}

	return nil
}
