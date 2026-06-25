// Package crypto provides age encryption/decryption wrappers for the vault.
// It supports three authentication methods: passphrase (scrypt), SSH key,
// and age identity file.
package crypto

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"filippo.io/age"
	"filippo.io/age/agessh"
)

// Encryptor can encrypt data.
type Encryptor interface {
	Encrypt(plaintext []byte) ([]byte, error)
}

// Decryptor can decrypt data.
type Decryptor interface {
	Decrypt(ciphertext []byte) ([]byte, error)
}

// Identity combines both encrypt and decrypt capabilities.
type Identity interface {
	Encryptor
	Decryptor
}

// PassphraseIdentity uses a passphrase with scrypt KDF for encryption.
type PassphraseIdentity struct {
	passphrase string
}

// NewPassphraseIdentity creates a new passphrase-based identity.
func NewPassphraseIdentity(passphrase string) *PassphraseIdentity {
	return &PassphraseIdentity{passphrase: passphrase}
}

// Encrypt encrypts data using the passphrase via scrypt.
func (p *PassphraseIdentity) Encrypt(plaintext []byte) ([]byte, error) {
	recipient, err := age.NewScryptRecipient(p.passphrase)
	if err != nil {
		return nil, fmt.Errorf("could not create scrypt recipient: %w", err)
	}
	// Set a reasonable work factor
	recipient.SetWorkFactor(18)

	var buf bytes.Buffer
	writer, err := age.Encrypt(&buf, recipient)
	if err != nil {
		return nil, fmt.Errorf("could not create encryptor: %w", err)
	}

	if _, err := writer.Write(plaintext); err != nil {
		return nil, fmt.Errorf("could not write encrypted data: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("could not finalize encryption: %w", err)
	}

	return buf.Bytes(), nil
}

// Decrypt decrypts data using the passphrase.
func (p *PassphraseIdentity) Decrypt(ciphertext []byte) ([]byte, error) {
	identity, err := age.NewScryptIdentity(p.passphrase)
	if err != nil {
		return nil, fmt.Errorf("could not create scrypt identity: %w", err)
	}

	reader, err := age.Decrypt(bytes.NewReader(ciphertext), identity)
	if err != nil {
		return nil, fmt.Errorf("could not decrypt: incorrect passphrase or corrupted vault")
	}

	plaintext, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("could not read decrypted data: %w", err)
	}

	return plaintext, nil
}

// SSHKeyIdentity uses an SSH key for encryption.
type SSHKeyIdentity struct {
	privateKeyPath string
	publicKey      string
}

// NewSSHKeyIdentity creates a new SSH key-based identity.
func NewSSHKeyIdentity(privateKeyPath string) (*SSHKeyIdentity, error) {
	// Read private key to extract public key
	privData, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("could not read SSH key %s: %w", privateKeyPath, err)
	}

	// Parse to get identities (for public key extraction)
	identities, err := agessh.ParseIdentity(privData)
	if err != nil {
		return nil, fmt.Errorf("could not parse SSH key: %w", err)
	}
	_ = identities

	// Read corresponding .pub file
	pubPath := privateKeyPath + ".pub"
	pubData, err := os.ReadFile(pubPath)
	if err != nil {
		return nil, fmt.Errorf("could not read SSH public key %s: %w", pubPath, err)
	}

	return &SSHKeyIdentity{
		privateKeyPath: privateKeyPath,
		publicKey:      strings.TrimSpace(string(pubData)),
	}, nil
}

// Encrypt encrypts data using the SSH public key.
func (s *SSHKeyIdentity) Encrypt(plaintext []byte) ([]byte, error) {
	recipient, err := agessh.ParseRecipient(s.publicKey)
	if err != nil {
		return nil, fmt.Errorf("could not parse SSH recipient: %w", err)
	}

	var buf bytes.Buffer
	writer, err := age.Encrypt(&buf, recipient)
	if err != nil {
		return nil, fmt.Errorf("could not create encryptor: %w", err)
	}

	if _, err := writer.Write(plaintext); err != nil {
		return nil, fmt.Errorf("could not write encrypted data: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("could not finalize encryption: %w", err)
	}

	return buf.Bytes(), nil
}

// Decrypt decrypts data using the SSH private key.
func (s *SSHKeyIdentity) Decrypt(ciphertext []byte) ([]byte, error) {
	privData, err := os.ReadFile(s.privateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("could not read SSH key: %w", err)
	}

	identity, err := agessh.ParseIdentity(privData)
	if err != nil {
		return nil, fmt.Errorf("could not parse SSH identity: %w", err)
	}

	reader, err := age.Decrypt(bytes.NewReader(ciphertext), identity)
	if err != nil {
		return nil, fmt.Errorf("could not decrypt: incorrect SSH key or corrupted vault")
	}

	plaintext, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("could not read decrypted data: %w", err)
	}

	return plaintext, nil
}

// AgeFileIdentity uses an age identity file for encryption.
type AgeFileIdentity struct {
	identityPath string
}

// NewAgeFileIdentity creates a new age identity file-based identity.
func NewAgeFileIdentity(identityPath string) *AgeFileIdentity {
	return &AgeFileIdentity{identityPath: identityPath}
}

// Encrypt encrypts data using the age public key derived from the identity file.
func (a *AgeFileIdentity) Encrypt(plaintext []byte) ([]byte, error) {
	identities, err := a.parseIdentities()
	if err != nil {
		return nil, err
	}

	// Extract recipients from identities
	recipients := make([]age.Recipient, 0, len(identities))
	for _, id := range identities {
		if r, ok := id.(*age.X25519Identity); ok {
			recipients = append(recipients, r.Recipient())
		}
	}

	if len(recipients) == 0 {
		return nil, fmt.Errorf("no valid age recipients found in identity file")
	}

	var buf bytes.Buffer
	writer, err := age.Encrypt(&buf, recipients...)
	if err != nil {
		return nil, fmt.Errorf("could not create encryptor: %w", err)
	}

	if _, err := writer.Write(plaintext); err != nil {
		return nil, fmt.Errorf("could not write encrypted data: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("could not finalize encryption: %w", err)
	}

	return buf.Bytes(), nil
}

// Decrypt decrypts data using the age identity file.
func (a *AgeFileIdentity) Decrypt(ciphertext []byte) ([]byte, error) {
	identities, err := a.parseIdentities()
	if err != nil {
		return nil, err
	}

	reader, err := age.Decrypt(bytes.NewReader(ciphertext), identities...)
	if err != nil {
		return nil, fmt.Errorf("could not decrypt: incorrect identity or corrupted vault")
	}

	plaintext, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("could not read decrypted data: %w", err)
	}

	return plaintext, nil
}

func (a *AgeFileIdentity) parseIdentities() ([]age.Identity, error) {
	f, err := os.Open(a.identityPath)
	if err != nil {
		return nil, fmt.Errorf("could not open identity file %s: %w", a.identityPath, err)
	}
	defer f.Close()

	identities, err := age.ParseIdentities(f)
	if err != nil {
		return nil, fmt.Errorf("could not parse identity file: %w", err)
	}

	return identities, nil
}
