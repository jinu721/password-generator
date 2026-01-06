package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

const (
	lowercase = "abcdefghijklmnopqrstuvwxyz"
	uppercase = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	numbers   = "0123456789"
	symbols   = "!@#$%^&*()_+-=[]{}|;:,.<>?"
)

type PasswordConfig struct {
	Length         int
	IncludeLower   bool
	IncludeUpper   bool
	IncludeNumbers bool
	IncludeSymbols bool
}

func (pc *PasswordConfig) buildCharset() string {
	charset := ""
	
	if pc.IncludeLower {
		charset += lowercase
	}
	if pc.IncludeUpper {
		charset += uppercase
	}
	if pc.IncludeNumbers {
		charset += numbers
	}
	if pc.IncludeSymbols {
		charset += symbols
	}
	
	return charset
}

func (pc *PasswordConfig) generatePassword() (string, error) {
	charset := pc.buildCharset()
	if charset == "" {
		return "", fmt.Errorf("no character types selected")
	}
	
	password := make([]byte, pc.Length)
	charsetLen := big.NewInt(int64(len(charset)))
	
	for i := 0; i < pc.Length; i++ {
		randomIndex, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			return "", fmt.Errorf("error generating random number: %v", err)
		}
		password[i] = charset[randomIndex.Int64()]
	}
	
	return string(password), nil
}

func generateMultiplePasswords(config *PasswordConfig, count int) ([]string, error) {
	passwords := make([]string, count)
	
	for i := 0; i < count; i++ {
		password, err := config.generatePassword()
		if err != nil {
			return nil, err
		}
		passwords[i] = password
	}
	
	return passwords, nil
}

func validateConfig(config *PasswordConfig) error {
	if config.Length < 1 {
		return fmt.Errorf("password length must be at least 1")
	}
	if config.Length > 256 {
		return fmt.Errorf("password length cannot exceed 256 characters")
	}
	if !config.IncludeLower && !config.IncludeUpper && !config.IncludeNumbers && !config.IncludeSymbols {
		return fmt.Errorf("at least one character type must be selected")
	}
	return nil
}