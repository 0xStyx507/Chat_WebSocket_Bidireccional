package auth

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
	argonMemory      = 64 * 1024
	argonIterations  = 3
	argonParallelism = 2
	argonKeyLength   = 32
	argonSaltLength  = 16
)

func HashPassword(password string) (string, error) {
	if password == "" {
		return "", errors.New("password cannot be empty")
	}
	salt := make([]byte, argonSaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}
	hash := argon2.IDKey([]byte(password), salt, argonIterations, argonMemory, argonParallelism, argonKeyLength)
	encode := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s", argonMemory, argonIterations, argonParallelism, encode(salt), encode(hash)), nil
}

func VerifyPassword(password, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" {
		return false, errors.New("invalid password hash format")
	}
	params, err := parseParams(parts[3])
	if err != nil {
		return false, err
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, errors.New("invalid password salt")
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, errors.New("invalid password digest")
	}
	if len(expected) != argonKeyLength {
		return false, errors.New("invalid password digest length")
	}
	actual := argon2.IDKey([]byte(password), salt, params.iterations, params.memory, params.parallelism, argonKeyLength)
	return subtle.ConstantTimeCompare(actual, expected) == 1, nil
}

type argonParams struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
}

func parseParams(value string) (argonParams, error) {
	params := argonParams{}
	for _, item := range strings.Split(value, ",") {
		parts := strings.SplitN(item, "=", 2)
		if len(parts) != 2 {
			return params, errors.New("invalid Argon2 parameters")
		}
		bits := 32
		if parts[0] == "p" {
			bits = 8
		}
		number, err := strconv.ParseUint(parts[1], 10, bits)
		if err != nil {
			return params, errors.New("invalid Argon2 parameter value")
		}
		switch parts[0] {
		case "m":
			// #nosec G115 -- ParseUint validates the configured 32-bit range.
			params.memory = uint32(number)
		case "t":
			// #nosec G115 -- ParseUint validates the configured 32-bit range.
			params.iterations = uint32(number)
		case "p":
			// #nosec G115 -- ParseUint validates the configured 8-bit range.
			params.parallelism = uint8(number)
		default:
			return params, errors.New("unknown Argon2 parameter")
		}
	}
	if params.memory == 0 || params.iterations == 0 || params.parallelism == 0 {
		return params, errors.New("incomplete Argon2 parameters")
	}
	return params, nil
}
