package main

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/binary"
	"encoding/base32"
	"fmt"
	"time"
)

func GenerateTOTP(secret string, offsetSteps int64) (string, error) {
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil {
		return "", err
	}

	counter := (time.Now().Unix() / 30) + offsetSteps

	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, uint64(counter))

	mac := hmac.New(sha1.New, key)
	mac.Write(buf)
	sum := mac.Sum(nil)

	offset := sum[len(sum)-1] & 0x0F
	truncated := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7FFFFFFF

	otp := truncated % 1000000
	return fmt.Sprintf("%06d", otp), nil
}

func ValidateTOTP(secret, code string) (bool, error) {
	for i := int64(-1); i <= 1; i++ {
		otp, err := GenerateTOTP(secret, i)
		if err != nil {
			return false, err
		}
		if otp == code {
			fmt.Printf("TOTP validated successfully with offset: %d\n", i)
			return true, nil
		}
	}
	return false, nil
}
