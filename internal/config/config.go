package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	App        AppConfig        `yaml:"app"`
	Tamagotchi TamagotchiConfig `yaml:"tamagotchi"`
	Memorials  []Memorial       `yaml:"memorials,omitempty"`

	storageDir     string
	fingerprint    []byte
	keyFingerprint []byte
	legacy         []byte
}

type AppConfig struct {
	Paused        bool          `yaml:"paused,omitempty"`
	Language      string        `yaml:"language"`
	SpeedPercent  int           `yaml:"speed_percent"`
	TickRemainder time.Duration `yaml:"tick_remainder_ns"`
	LastLogin     time.Time     `yaml:"last_login"`
	CurrentLogin  time.Time     `yaml:"current_login"`
	SaveDirectory string        `yaml:"save_directory"`
}

// SleepState measures time at the normal (50%) pace, independently of wall
// clocks, so pausing and changes of speed preserve the remaining rest.
type SleepState struct {
	Option  int           `yaml:"option"`
	Elapsed time.Duration `yaml:"elapsed_ns"`
}

type Memorial struct {
	Name     string    `yaml:"name"`
	Species  string    `yaml:"species"`
	Stage    string    `yaml:"stage"`
	AgeTicks int64     `yaml:"age_ticks"`
	Born     time.Time `yaml:"born"`
	Died     time.Time `yaml:"died"`
	Cause    string    `yaml:"cause"`
}

type TamagotchiConfig struct {
	PauseOnExit      bool        `yaml:"pause_on_exit,omitempty"`
	PausesUsed       int         `yaml:"pauses_used,omitempty"`
	Sleep            *SleepState `yaml:"sleep,omitempty"`
	Died             time.Time   `yaml:"died,omitempty"`
	AgeTicks         *int64      `yaml:"age_ticks,omitempty"`
	Species          string      `yaml:"species"`
	HealthyTicks     int         `yaml:"healthy_ticks"`
	Cleanliness      int         `yaml:"cleanliness"`
	GroomTicks       int         `yaml:"groom_ticks"`
	DiaperDayTicks   int         `yaml:"diaper_day_ticks"`
	DiaperEventCount int         `yaml:"diaper_event_count"`
	DiaperNextEvent  int         `yaml:"diaper_next_event"`
	DiaperEvents     [5]int      `yaml:"diaper_events"`
	Diaper           int         `yaml:"diaper"`
	LastChange       time.Time   `yaml:"last_change"`
	Grooming         int         `yaml:"grooming"`
	CareTicks        int         `yaml:"care_ticks"`
	SatedTicks       float64     `yaml:"sated_ticks,omitempty"`
	BoredTicks       int         `yaml:"bored_ticks,omitempty"`
	LastWash         time.Time   `yaml:"last_wash"`
	LastBrush        time.Time   `yaml:"last_brush"`
	Name             string      `yaml:"name"`
	Age              int         `yaml:"age"`
	Hunger           int         `yaml:"hunger"`    // 0-100, 0 = full, 100 = starving
	Happiness        int         `yaml:"happiness"` // 0-100, 0 = very sad, 100 = very happy
	Health           int         `yaml:"health"`    // 0-100, 0 = dead, 100 = healthy
	Energy           int         `yaml:"energy"`    // 0-100, 0 = tired, 100 = energetic
	Weight           float64     `yaml:"weight"`    // in grams
	Stage            string      `yaml:"stage"`     // ten stages from egg through adult
	Created          time.Time   `yaml:"created"`
	LastFed          time.Time   `yaml:"last_fed"`
	LastPlay         time.Time   `yaml:"last_play"`
	LastSleep        time.Time   `yaml:"last_sleep"`
	IsAlive          bool        `yaml:"is_alive"`
	DeathCause       string      `yaml:"death_cause,omitempty"`
}

func LoadConfig() (*Config, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	appConfigDir := filepath.Join(configDir, "asciianimal")
	if err := os.MkdirAll(appConfigDir, 0700); err != nil {
		return nil, err
	}

	configPath := filepath.Join(appConfigDir, "config.yml")

	cfg := &Config{
		App: AppConfig{
			Language:      "en",
			SpeedPercent:  50,
			CurrentLogin:  time.Now(),
			SaveDirectory: appConfigDir,
		},
		Tamagotchi: TamagotchiConfig{
			Cleanliness: 100, Diaper: 100, Grooming: 100,
			Name:      "Tammy",
			Age:       0,
			Hunger:    50,
			Happiness: 50,
			Health:    100,
			Energy:    100,
			Weight:    50.0,
			Stage:     "egg",
			Created:   time.Now(),
			LastFed:   time.Now(),
			LastPlay:  time.Now(),
			LastSleep: time.Now(),
			IsAlive:   true,
		},
	}

	// The active save takes precedence. An invalid/missing protected save must
	// never fall back to an old pet or silently start a new one.
	cfg.storageDir = appConfigDir
	data, err := readSaveFile(configPath)
	if err == nil {
		cfg.fingerprint = saveFingerprint(data)
		if err := decodeSave(data, appConfigDir, cfg); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	} else {
		if _, keyErr := os.Lstat(filepath.Join(appConfigDir, keyFile)); keyErr == nil {
			return nil, fmt.Errorf("%w: protected save is missing; restore config.yml and its .save-key together", ErrSaveIntegrity)
		} else if !os.IsNotExist(keyErr) {
			return nil, keyErr
		}
		for _, name := range []string{"ttymagotchi", "termagotchi"} {
			original, readErr := readSaveFile(filepath.Join(configDir, name, "config.yml"))
			if os.IsNotExist(readErr) {
				continue
			}
			if readErr != nil {
				return nil, readErr
			}
			if err := yaml.Unmarshal(original, cfg); err != nil {
				return nil, err
			}
			cfg.legacy = original
			break
		}
	}

	switch cfg.App.Language {
	case "en", "fr", "es", "de", "nl":
	default:
		cfg.App.Language = "en"
	}
	cfg.Tamagotchi.GroomTicks = max(0, min(20, cfg.Tamagotchi.GroomTicks))
	cfg.Tamagotchi.SatedTicks = max(0, min(4, cfg.Tamagotchi.SatedTicks))
	cfg.Tamagotchi.BoredTicks = max(0, min(4, cfg.Tamagotchi.BoredTicks))
	cfg.Tamagotchi.HealthyTicks = max(0, min(4, cfg.Tamagotchi.HealthyTicks))
	cfg.App.SpeedPercent = max(0, min(100, cfg.App.SpeedPercent))
	cfg.Tamagotchi.Cleanliness = max(0, min(100, cfg.Tamagotchi.Cleanliness))
	cfg.Tamagotchi.Diaper = max(0, min(100, cfg.Tamagotchi.Diaper))
	cfg.Tamagotchi.Grooming = max(0, min(100, cfg.Tamagotchi.Grooming))
	if cfg.Tamagotchi.Health <= 0 {
		cfg.Tamagotchi.Health = 0
		cfg.Tamagotchi.IsAlive = false
	}

	cfg.App.SaveDirectory = appConfigDir

	// Update current login time
	cfg.App.CurrentLogin = time.Now()

	return cfg, nil
}

// SaveConfig atomically writes an authenticated, encrypted snapshot. Configs must
// first be loaded so test helpers or stale app instances cannot overwrite a pet.
func SaveConfig(cfg *Config) error { return saveConfig(cfg) }
