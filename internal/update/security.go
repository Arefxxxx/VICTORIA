package update

import (
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

func decodePublicKey(encoded string) (ed25519.PublicKey, error) {
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("public key is not valid base64: %w", err)
	}
	if len(decoded) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("Ed25519 public key must be %d bytes", ed25519.PublicKeySize)
	}
	return ed25519.PublicKey(decoded), nil
}

func verifySignature(key ed25519.PublicKey, expectedKeyID string, signature Signature, message []byte, algorithm string) error {
	if len(key) != ed25519.PublicKeySize {
		return fmt.Errorf("trusted public key is not configured")
	}
	if signature.KeyID == "" || signature.KeyID != expectedKeyID {
		return fmt.Errorf("signature key ID does not match the trusted key")
	}
	if signature.Algorithm != algorithm {
		return fmt.Errorf("signature algorithm %q is not accepted; expected %q", signature.Algorithm, algorithm)
	}
	decoded, err := base64.StdEncoding.DecodeString(signature.Value)
	if err != nil {
		return fmt.Errorf("signature is not valid base64: %w", err)
	}
	if len(decoded) != ed25519.SignatureSize {
		return fmt.Errorf("Ed25519 signature must be %d bytes", ed25519.SignatureSize)
	}
	if !ed25519.Verify(key, message, decoded) {
		return fmt.Errorf("cryptographic signature verification failed")
	}
	return nil
}

func validSignatureValue(value string) bool {
	decoded, err := base64.StdEncoding.DecodeString(value)
	return err == nil && len(decoded) == ed25519.SignatureSize
}

func validSHA256(value string) bool {
	decoded, err := hex.DecodeString(value)
	return err == nil && len(decoded) == sha256.Size
}

func verifySHA256(expected string, actual []byte) error {
	expectedBytes, err := hex.DecodeString(expected)
	if err != nil || len(expectedBytes) != sha256.Size || len(actual) != sha256.Size {
		return fmt.Errorf("package SHA-256 digest is invalid")
	}
	if subtle.ConstantTimeCompare(expectedBytes, actual) != 1 {
		return fmt.Errorf("package checksum does not match the registered SHA-256 digest")
	}
	return nil
}

func packageDigest(data []byte) [sha256.Size]byte {
	return sha256.Sum256(data)
}
