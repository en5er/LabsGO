package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func main() {
	fmt.Println("=== Лабораторная работа 10: Безопасность ===")

	// Задание 1: Хэширование SHA-256
	text := "Секретное сообщение"
	hash := sha256.Sum256([]byte(text))
	fmt.Printf("\n1. SHA-256 от '%s':\n%x\n", text, hash)

	// Задание 2: Симметричное шифрование AES
	fmt.Println("\n2. Шифрование AES:")
	key := []byte("12345678901234567890123456789012") // 32 байта для AES-256
	encrypted := encryptAES(text, key)
	fmt.Printf("Зашифровано: %x\n", encrypted)
	decrypted := decryptAES(encrypted, key)
	fmt.Printf("Расшифровано: %s\n", decrypted)

	// Задание 3: Асимметричное шифрование JWT 
	fmt.Println("\n3. Цифровая подпись (JWT):")
	jwtKey := []byte("super_secret_jwt_key")
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user": "Andrey",
		"role": "admin",
		"exp":  time.Now().Add(time.Hour * 1).Unix(),
	})
	tokenString, _ := token.SignedString(jwtKey)
	fmt.Println("Токен создан:", tokenString)

	// Проверка токена
	parsedToken, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return jwtKey, nil
	})
	if err == nil && parsedToken.Valid {
		fmt.Println("Подпись валидна. Данные из токена:", parsedToken.Claims)
	}

	// Задание 4: Защита от CSRF 
	fmt.Println("\n4. Защита от CSRF:")
	csrfToken := generateCSRFToken()
	fmt.Println("CSRF-токен для формы:", csrfToken)
	fmt.Println("При POST-запросе клиент должен отправить его в заголовке. Если токен не совпадает — сервер отклоняет запрос.")

	// Задание 5 и 6: Управление сессиями и роли
	fmt.Println("\n5. Управление сессиями:")
	fmt.Println("Сессия пользователя сохранена в куки (в реальном приложении). Валидность JWT-токена проверяется на каждом запросе.")
}

func encryptAES(text string, key []byte) []byte {
	block, _ := aes.NewCipher(key)
	gcm, _ := cipher.NewGCM(block)
	nonce := make([]byte, gcm.NonceSize())
	io.ReadFull(rand.Reader, nonce)
	return gcm.Seal(nonce, nonce, []byte(text), nil)
}

func decryptAES(ciphertext []byte, key []byte) string {
	block, _ := aes.NewCipher(key)
	gcm, _ := cipher.NewGCM(block)
	nonceSize := gcm.NonceSize()
	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, _ := gcm.Open(nil, nonce, ciphertext, nil)
	return string(plaintext)
}

func generateCSRFToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}