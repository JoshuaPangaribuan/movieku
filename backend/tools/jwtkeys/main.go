package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-jose/go-jose/v4"
)

func main() {
	directory := flag.String("dir", "../infrastructure/kratos/keys", "directory that receives the key sets")
	flag.Parse()
	if err := run(*directory); err != nil {
		fmt.Fprintln(os.Stderr, "jwtkeys:", err)
		os.Exit(1)
	}
}

func run(directory string) error {
	key, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		return err
	}
	signing := jose.JSONWebKey{Key: key, KeyID: rand.Text(), Algorithm: string(jose.ES384), Use: "sig"}

	if err := os.MkdirAll(directory, 0o755); err != nil {
		return err
	}
	if err := writeNewKeySet(filepath.Join(directory, "signing.jwks.json"), signing, 0o600); err != nil {
		return err
	}
	return writeNewKeySet(filepath.Join(directory, "verification.jwks.json"), signing.Public(), 0o644)
}

func writeNewKeySet(path string, key jose.JSONWebKey, permissions os.FileMode) error {
	content, err := json.MarshalIndent(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{key}}, "", "  ")
	if err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, permissions)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(content)
	return errors.Join(writeErr, file.Close())
}
