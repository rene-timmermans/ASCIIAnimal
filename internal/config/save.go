package config

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"gopkg.in/yaml.v3"
)

const keyFile = ".save-key"
const saveFormat = "asciianimal-encrypted-save"

var saveMu sync.Mutex
var ErrSaveIntegrity = errors.New("save integrity check failed")
var ErrSaveConflict = errors.New("save changed since it was loaded; refusing to overwrite it")

type sealedSave struct {
	Format  string `yaml:"format"`
	Version int    `yaml:"version"`
	Nonce   string `yaml:"nonce"`
	Data    string `yaml:"data"`
}

func saveFingerprint(data []byte) []byte { h := sha256.Sum256(data); return h[:] }
func readSaveFile(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("save is not a regular file: %s", path)
	}
	if info.Size() > 1024*1024 {
		return nil, fmt.Errorf("save is too large: %s", path)
	}
	return os.ReadFile(path)
}
func saveCipher(dir string) (cipher.AEAD, []byte, error) {
	key, err := readSaveFile(filepath.Join(dir, keyFile))
	if err != nil {
		return nil, nil, fmt.Errorf("%w: cannot read .save-key: %v", ErrSaveIntegrity, err)
	}
	if len(key) != 32 {
		return nil, nil, fmt.Errorf("%w: invalid .save-key", ErrSaveIntegrity)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, err
	}
	aead, err := cipher.NewGCM(block)
	return aead, saveFingerprint(key), err
}

func decodeSave(data []byte, dir string, cfg *Config) error {
	var envelope sealedSave
	if err := yaml.Unmarshal(data, &envelope); err != nil {
		return err
	}
	if envelope.Format == "" {
		if _, err := os.Lstat(filepath.Join(dir, keyFile)); err == nil {
			return fmt.Errorf("%w: refusing an unprotected replacement of an existing save", ErrSaveIntegrity)
		} else if !os.IsNotExist(err) {
			return err
		}
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return err
		}
		cfg.legacy = append([]byte(nil), data...)
		return nil
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&envelope); err != nil {
		return fmt.Errorf("%w: %v", ErrSaveIntegrity, err)
	}
	if envelope.Format != saveFormat || envelope.Version != 1 {
		return fmt.Errorf("%w: unsupported save format", ErrSaveIntegrity)
	}
	aead, keyFingerprint, err := saveCipher(dir)
	if err != nil {
		return err
	}
	nonce, err := base64.StdEncoding.DecodeString(envelope.Nonce)
	if err != nil || len(nonce) != aead.NonceSize() {
		return fmt.Errorf("%w: invalid nonce", ErrSaveIntegrity)
	}
	encrypted, err := base64.StdEncoding.DecodeString(envelope.Data)
	if err != nil {
		return fmt.Errorf("%w: invalid data", ErrSaveIntegrity)
	}
	plain, err := aead.Open(nil, nonce, encrypted, []byte(saveFormat+":1"))
	if err != nil {
		return fmt.Errorf("%w: save was modified or .save-key does not match; the pet has not been reset", ErrSaveIntegrity)
	}
	if err := yaml.Unmarshal(plain, cfg); err != nil {
		return err
	}
	cfg.keyFingerprint = keyFingerprint
	return nil
}

func saveConfig(cfg *Config) error {
	saveMu.Lock()
	defer saveMu.Unlock()
	if cfg == nil || cfg.storageDir == "" {
		return errors.New("save must be loaded before it can be written")
	}
	dir := cfg.storageDir
	path := filepath.Join(dir, "config.yml")
	current, err := readSaveFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if len(cfg.fingerprint) > 0 {
		if err != nil || !bytes.Equal(saveFingerprint(current), cfg.fingerprint) {
			return ErrSaveConflict
		}
	} else if err == nil {
		return ErrSaveConflict
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	// Retain a once-only copy of an imported plain-text save, with private access.
	if cfg.legacy != nil {
		backup, err := os.OpenFile(filepath.Join(dir, "config.yml.legacy-backup"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err == nil {
			_, writeErr := backup.Write(cfg.legacy)
			if writeErr == nil {
				writeErr = backup.Sync()
			}
			closeErr := backup.Close()
			if writeErr != nil {
				return writeErr
			}
			if closeErr != nil {
				return closeErr
			}
		} else if !os.IsExist(err) {
			return err
		}
	}
	keyPath := filepath.Join(dir, keyFile)
	created := false
	if _, err := os.Lstat(keyPath); os.IsNotExist(err) {
		if len(cfg.keyFingerprint) > 0 {
			return fmt.Errorf("%w: .save-key is missing", ErrSaveIntegrity)
		}
		key := make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			return err
		}
		f, err := os.OpenFile(keyPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return err
		}
		created = true
		_, writeErr := f.Write(key)
		if writeErr == nil {
			writeErr = f.Sync()
		}
		closeErr := f.Close()
		if writeErr != nil {
			os.Remove(keyPath)
			return writeErr
		}
		if closeErr != nil {
			os.Remove(keyPath)
			return closeErr
		}
	} else if err != nil {
		return err
	}
	committed := false
	defer func() {
		if created && !committed {
			_ = os.Remove(keyPath)
		}
	}()
	aead, keyFingerprint, err := saveCipher(dir)
	if err != nil {
		return err
	}
	if len(cfg.keyFingerprint) > 0 && !bytes.Equal(cfg.keyFingerprint, keyFingerprint) {
		return fmt.Errorf("%w: .save-key changed while the game was running", ErrSaveIntegrity)
	}
	cfg.App.SaveDirectory = dir
	plain, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	encrypted := aead.Seal(nil, nonce, plain, []byte(saveFormat+":1"))
	data, err := yaml.Marshal(sealedSave{saveFormat, 1, base64.StdEncoding.EncodeToString(nonce), base64.StdEncoding.EncodeToString(encrypted)})
	if err != nil {
		return err
	}
	if err := atomicSave(path, data); err != nil {
		return err
	}
	committed = true
	cfg.fingerprint = saveFingerprint(data)
	cfg.keyFingerprint = keyFingerprint
	cfg.legacy = nil
	return nil
}

func atomicSave(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".save-*")
	if err != nil {
		return err
	}
	temp := f.Name()
	defer os.Remove(temp)
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(temp, path); err != nil {
		return err
	}
	// The rename is the commit point. Directory fsync is best effort on platforms
	// that do not support syncing directories; never delete the key after a commit.
	if dir, err := os.Open(filepath.Dir(path)); err == nil {
		_ = dir.Sync()
		_ = dir.Close()
	}
	return nil
}
