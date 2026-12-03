package config

import (
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func protectedPet(t *testing.T) (*Config, string) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.App.LastLogin = time.Now()
	cfg.Tamagotchi.Name = "My existing pet"
	cfg.Tamagotchi.Health = 72
	if err := SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	return cfg, filepath.Join(cfg.App.SaveDirectory, "config.yml")
}
func TestProtectedSaveRoundTripAndPrivatePermissions(t *testing.T) {
	cfg, path := protectedPet(t)
	cfg.App.Paused = true
	cfg.Tamagotchi.AgeTicks = new(int64)
	*cfg.Tamagotchi.AgeTicks = 351
	if err := SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "My existing pet") || strings.Contains(string(data), "health:") || strings.Contains(string(data), "paused:") {
		t.Fatal("game state is still editable plaintext")
	}
	loaded, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Tamagotchi.Name != cfg.Tamagotchi.Name || loaded.Tamagotchi.Health != 72 || !loaded.App.Paused || *loaded.Tamagotchi.AgeTicks != 351 {
		t.Fatal("protected round trip lost state")
	}
	for _, p := range []string{path, filepath.Join(cfg.App.SaveDirectory, keyFile)} {
		info, err := os.Stat(p)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatal("save/key must be private", p, err)
		}
	}
}
func TestModifiedSaveNeverBecomesANewPet(t *testing.T) {
	for _, kind := range []string{"ciphertext", "key", "missing-key", "plaintext-replacement", "missing-save"} {
		t.Run(kind, func(t *testing.T) {
			cfg, path := protectedPet(t)
			switch kind {
			case "ciphertext":
				data, _ := os.ReadFile(path)
				var envelope sealedSave
				if err := yaml.Unmarshal(data, &envelope); err != nil {
					t.Fatal(err)
				}
				encrypted, _ := base64.StdEncoding.DecodeString(envelope.Data)
				encrypted[0] ^= 1
				envelope.Data = base64.StdEncoding.EncodeToString(encrypted)
				changed, _ := yaml.Marshal(envelope)
				if err := os.WriteFile(path, changed, 0600); err != nil {
					t.Fatal(err)
				}
			case "key":
				if err := os.WriteFile(filepath.Join(cfg.App.SaveDirectory, keyFile), make([]byte, 32), 0600); err != nil {
					t.Fatal(err)
				}
			case "missing-key":
				if err := os.Remove(filepath.Join(cfg.App.SaveDirectory, keyFile)); err != nil {
					t.Fatal(err)
				}
			case "plaintext-replacement":
				if err := os.WriteFile(path, []byte("tamagotchi:\n  name: Cheat\n  health: 100\n"), 0600); err != nil {
					t.Fatal(err)
				}
			case "missing-save":
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			}
			before, _ := os.ReadFile(path)
			if _, err := LoadConfig(); !errors.Is(err, ErrSaveIntegrity) {
				t.Fatalf("%s: did not refuse tampering: %v", kind, err)
			}
			after, _ := os.ReadFile(path)
			if string(before) != string(after) {
				t.Fatal("invalid save was overwritten")
			}
		})
	}
}
func TestSaveRejectsStaleAndUninitializedWriters(t *testing.T) {
	cfg, path := protectedPet(t)
	peer, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Tamagotchi.Health = 65
	if err := SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(path)
	if err := SaveConfig(peer); !errors.Is(err, ErrSaveConflict) {
		t.Fatal("stale instance overwrote newer save", err)
	}
	if err := SaveConfig(&Config{}); err == nil {
		t.Fatal("uninitialized test config can overwrite a real pet")
	}
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Fatal("refused writer changed file")
	}
}
func TestPlainSaveMigrationKeepsOriginalBackup(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	original := []byte("app:\n  last_login: 2026-12-03T10:00:00Z\ntamagotchi:\n  name: Original\n  health: 72\n  is_alive: true\n")
	path := filepath.Join(cfg.App.SaveDirectory, "config.yml")
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err = LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if err := SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	backup, err := os.ReadFile(path + ".legacy-backup")
	if err != nil || string(backup) != string(original) {
		t.Fatal("migration backup lost", err)
	}
	cfg, err = LoadConfig()
	if err != nil || cfg.Tamagotchi.Name != "Original" || cfg.Tamagotchi.Health != 72 {
		t.Fatal("migration replaced existing pet", err)
	}
}

func TestKeyChangedWhileRunningCannotBeResigned(t *testing.T) {
	for _, remove := range []bool{false, true} {
		t.Run(map[bool]string{false: "changed", true: "deleted"}[remove], func(t *testing.T) {
			cfg, path := protectedPet(t)
			before, _ := os.ReadFile(path)
			key := filepath.Join(cfg.App.SaveDirectory, keyFile)
			if remove {
				if err := os.Remove(key); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(key, make([]byte, 32), 0600); err != nil {
				t.Fatal(err)
			}
			if err := SaveConfig(cfg); !errors.Is(err, ErrSaveIntegrity) {
				t.Fatal("changed key accepted", err)
			}
			after, _ := os.ReadFile(path)
			if string(before) != string(after) {
				t.Fatal("old save was overwritten after changing key")
			}
		})
	}
}
