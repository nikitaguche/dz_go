package encryptor

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"io"
	"os"
)

type Encryptor struct {
	Key string
}

func NewEncryptor() *Encryptor {
	key := os.Getenv("KEY")
	if key == ""{
		panic("Не передан параметр key в переменные окружегния")
	}
	return &Encryptor{
		Key : key,
	}
}

func (enc *Encryptor) Encrypt(plainStr []byte) []byte{
	block, err := aes.NewCipher([]byte(enc.Key))
	if err != nil{
		panic(err.Error())
	}
	aesGcm, err := cipher.NewGCM(block)
	if err != nil{
		panic(err.Error())
	}

	nonce := make([]byte, aesGcm.NonceSize())
	_, err = io.ReadFull(rand.Reader, nonce)
	if err != nil{
		panic(err.Error())
	}

	return aesGcm.Seal(nonce,nonce, plainStr, nil)

}

func (enc *Encryptor) Decrypt(encryptedStr []byte) []byte{
	block, err := aes.NewCipher([]byte(enc.Key))
	if err != nil{
		panic(err.Error())
	}
	aesGcm, err := cipher.NewGCM(block)
	if err != nil{
		panic(err.Error())
	}
	
	nonceSize := aesGcm.NonceSize()
	nonce := encryptedStr[:nonceSize]
	cipherText := encryptedStr[nonceSize:]

	plainText, err := aesGcm.Open(nil, nonce, cipherText, nil)
	if err != nil{
		panic(err.Error())
	}
	return plainText
}