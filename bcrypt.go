package main

import (
	"fmt"
	"log"
	"os"

	"golang.org/x/crypto/bcrypt"
)

func CreatePass(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func CheckPass(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil {
		log.Printf("CompareHashAndPassword:%v", err)
	}
	return err == nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run bcrypt.go <password>")
		return
	}
	password := os.Args[1]
	pass, err := CreatePass(password) // ignore error for the sake of simplicity
	if err != nil {
		log.Fatalf("failed to generate hash: %v", err)
	}

	fmt.Println("Password:", password)
	fmt.Println("Pass    :", pass)

	match := CheckPass(password, pass)
	fmt.Println("Match   :", match)
}
