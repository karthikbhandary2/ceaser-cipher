package main

import (
	"fmt"
	"strings"
)

const original = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"

func hashLetter(key int, letter string) (result string) {
	runes := []rune(letter)
	lastLetter := string(runes[len(letter) - key: len(letter)])
	leftOver := string(runes[0:len(letter) - key])
	return fmt.Sprintf(`%s%s`, lastLetter, leftOver)
}

func encrypt(key int, plainText string) (result string) {
	hashLetter := hashLetter(key, original)
	var hashedString = ""
	findOne := func(r rune) rune {
		pos := strings.Index(original, string([]rune{r}))
		if pos != -1 {
			letterPosition := (pos + len(original)) % len(original)
			hashedString = hashedString + string(hashLetter[letterPosition])
			return r
		}
		return r

	}

	strings.Map(findOne, plainText)
	return hashedString
}

func decrypt(key int, encryptedText string) (result string) {
	hashLetter := hashLetter(key, original)
	var hashedString = ""
	findOne := func(r rune) rune {
		pos := strings.Index(hashLetter, string([]rune{r}))
		if pos != -1 {
			letterPosition := (pos + len(hashLetter)) % len(hashLetter)
			hashedString = hashedString + string(original[letterPosition])
			return r
		}
		return r
	}
	strings.Map(findOne, encryptedText)
	return hashedString
}

func main() {
	plainText := "HELLOWORLD"
	fmt.Println("Plain Text:", plainText)
	encrypted := encrypt(5, plainText)
	fmt.Println("Encrypted Text: ", encrypted)
	decrypted := decrypt(5, encrypted)
	fmt.Println("Decrypted Text: ", decrypted)
}