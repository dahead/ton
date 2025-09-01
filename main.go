package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/hajimehoshi/oto/v2"
	"github.com/spf13/viper"
)

const (
	NOTE_B0  = 31
	NOTE_C1  = 33
	NOTE_CS1 = 35
	NOTE_D1  = 37
	NOTE_DS1 = 39
	NOTE_E1  = 41
	NOTE_F1  = 44
	NOTE_FS1 = 46
	NOTE_G1  = 49
	NOTE_GS1 = 52
	NOTE_A1  = 55
	NOTE_AS1 = 58
	NOTE_B1  = 62
	NOTE_C2  = 65
	NOTE_CS2 = 69
	NOTE_D2  = 73
	NOTE_DS2 = 78
	NOTE_E2  = 82
	NOTE_F2  = 87
	NOTE_FS2 = 93
	NOTE_G2  = 98
	NOTE_GS2 = 104
	NOTE_A2  = 110
	NOTE_AS2 = 117
	NOTE_B2  = 123
	NOTE_C3  = 131
	NOTE_CS3 = 139
	NOTE_D3  = 147
	NOTE_DS3 = 156
	NOTE_E3  = 165
	NOTE_F3  = 175
	NOTE_FS3 = 185
	NOTE_G3  = 196
	NOTE_GS3 = 208
	NOTE_A3  = 220
	NOTE_AS3 = 233
	NOTE_B3  = 247
	NOTE_C4  = 262
	NOTE_CS4 = 277
	NOTE_D4  = 294
	NOTE_DS4 = 311
	NOTE_E4  = 330
	NOTE_F4  = 349
	NOTE_FS4 = 370
	NOTE_G4  = 392
	NOTE_GS4 = 415
	NOTE_A4  = 440
	NOTE_AS4 = 466
	NOTE_B4  = 494
	NOTE_C5  = 523
	NOTE_CS5 = 554
	NOTE_D5  = 587
	NOTE_DS5 = 622
	NOTE_E5  = 659
	NOTE_F5  = 698
	NOTE_FS5 = 740
	NOTE_G5  = 784
	NOTE_GS5 = 831
	NOTE_A5  = 880
	NOTE_AS5 = 932
	NOTE_B5  = 988
	NOTE_C6  = 1047
	NOTE_CS6 = 1109
	NOTE_D6  = 1175
	NOTE_DS6 = 1245
	NOTE_E6  = 1319
	NOTE_F6  = 1397
	NOTE_FS6 = 1480
	NOTE_G6  = 1568
	NOTE_GS6 = 1661
	NOTE_A6  = 1760
	NOTE_AS6 = 1865
	NOTE_B6  = 1976
	NOTE_C7  = 2093
	NOTE_CS7 = 2217
	NOTE_D7  = 2349
	NOTE_DS7 = 2489
	NOTE_E7  = 2637
	NOTE_F7  = 2794
	NOTE_FS7 = 2960
	NOTE_G7  = 3136
	NOTE_GS7 = 3322
	NOTE_A7  = 3520
	NOTE_AS7 = 3729
	NOTE_B7  = 3951
	NOTE_C8  = 4186
	NOTE_CS8 = 4435
	NOTE_D8  = 4699
	NOTE_DS8 = 4978
)

var noteMap = map[string]float64{
	"NOTE_B0": NOTE_B0, "NOTE_C1": NOTE_C1, "NOTE_CS1": NOTE_CS1, "NOTE_D1": NOTE_D1,
	"NOTE_DS1": NOTE_DS1, "NOTE_E1": NOTE_E1, "NOTE_F1": NOTE_F1, "NOTE_FS1": NOTE_FS1,
	"NOTE_G1": NOTE_G1, "NOTE_GS1": NOTE_GS1, "NOTE_A1": NOTE_A1, "NOTE_AS1": NOTE_AS1,
	"NOTE_B1": NOTE_B1, "NOTE_C2": NOTE_C2, "NOTE_CS2": NOTE_CS2, "NOTE_D2": NOTE_D2,
	"NOTE_DS2": NOTE_DS2, "NOTE_E2": NOTE_E2, "NOTE_F2": NOTE_F2, "NOTE_FS2": NOTE_FS2,
	"NOTE_G2": NOTE_G2, "NOTE_GS2": NOTE_GS2, "NOTE_A2": NOTE_A2, "NOTE_AS2": NOTE_AS2,
	"NOTE_B2": NOTE_B2, "NOTE_C3": NOTE_C3, "NOTE_CS3": NOTE_CS3, "NOTE_D3": NOTE_D3,
	"NOTE_DS3": NOTE_DS3, "NOTE_E3": NOTE_E3, "NOTE_F3": NOTE_F3, "NOTE_FS3": NOTE_FS3,
	"NOTE_G3": NOTE_G3, "NOTE_GS3": NOTE_GS3, "NOTE_A3": NOTE_A3, "NOTE_AS3": NOTE_AS3,
	"NOTE_B3": NOTE_B3, "NOTE_C4": NOTE_C4, "NOTE_CS4": NOTE_CS4, "NOTE_D4": NOTE_D4,
	"NOTE_DS4": NOTE_DS4, "NOTE_E4": NOTE_E4, "NOTE_F4": NOTE_F4, "NOTE_FS4": NOTE_FS4,
	"NOTE_G4": NOTE_G4, "NOTE_GS4": NOTE_GS4, "NOTE_A4": NOTE_A4, "NOTE_AS4": NOTE_AS4,
	"NOTE_B4": NOTE_B4, "NOTE_C5": NOTE_C5, "NOTE_CS5": NOTE_CS5, "NOTE_D5": NOTE_D5,
	"NOTE_DS5": NOTE_DS5, "NOTE_E5": NOTE_E5, "NOTE_F5": NOTE_F5, "NOTE_FS5": NOTE_FS5,
	"NOTE_G5": NOTE_G5, "NOTE_GS5": NOTE_GS5, "NOTE_A5": NOTE_A5, "NOTE_AS5": NOTE_AS5,
	"NOTE_B5": NOTE_B5, "NOTE_C6": NOTE_C6, "NOTE_CS6": NOTE_CS6, "NOTE_D6": NOTE_D6,
	"NOTE_DS6": NOTE_DS6, "NOTE_E6": NOTE_E6, "NOTE_F6": NOTE_F6, "NOTE_FS6": NOTE_FS6,
	"NOTE_G6": NOTE_G6, "NOTE_GS6": NOTE_GS6, "NOTE_A6": NOTE_A6, "NOTE_AS6": NOTE_AS6,
	"NOTE_B6": NOTE_B6, "NOTE_C7": NOTE_C7, "NOTE_CS7": NOTE_CS7, "NOTE_D7": NOTE_D7,
	"NOTE_DS7": NOTE_DS7, "NOTE_E7": NOTE_E7, "NOTE_F7": NOTE_F7, "NOTE_FS7": NOTE_FS7,
	"NOTE_G7": NOTE_G7, "NOTE_GS7": NOTE_GS7, "NOTE_A7": NOTE_A7, "NOTE_AS7": NOTE_AS7,
	"NOTE_B7": NOTE_B7, "NOTE_C8": NOTE_C8, "NOTE_CS8": NOTE_CS8, "NOTE_D8": NOTE_D8,
	"NOTE_DS8": NOTE_DS8,
}

type WaveType int

const (
	Sine WaveType = iota
	Square
	Sawtooth
)

type Config struct {
	BasePatternDir string `json:"base_pattern_dir" mapstructure:"base_pattern_dir"`
	Repeat         bool   `json:"repeat" mapstructure:"repeat"`
	Sort           string `json:"sort" mapstructure:"sort"`
}

type Command struct {
	Type     string
	Freq     float64
	Duration time.Duration
	Count    int
	Commands []Command
	Wave     WaveType
	Volume   float64
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		// Default behavior
		defaultBehavior()
		return
	}

	switch args[0] {
	case "--play":
		if len(args) < 2 {
			printHelp()
			return
		}
		if _, err := os.Stat(args[1]); err == nil {
			// It's a file path
			playFile(args[1])
		} else {
			// It's a tone pattern string
			playPattern(args[1])
		}
	case "--config":
		if len(args) < 2 {
			printHelp()
			return
		}
		playWithConfig(args[1])
	case "--test":
		playTestSounds()
	case "--help", "-h":
		printHelp()
	default:
		printHelp()
	}
}

func defaultBehavior() {
	config, err := loadConfig()
	if err != nil {
		printHelp()
		return
	}

	files, err := getToneFiles(config.BasePatternDir)
	if err != nil || len(files) == 0 {
		printHelp()
		return
	}

	// Sort files if needed
	if config.Sort == "asc" {
		sort.Strings(files)
	} else if config.Sort == "desc" {
		sort.Sort(sort.Reverse(sort.StringSlice(files)))
	}

	ctx, ready, err := oto.NewContext(44100, 1, 2)
	if err != nil {
		fmt.Printf("Error initializing audio: %v\n", err)
		return
	}
	<-ready

	for {
		for _, file := range files {
			playToneFile(ctx, filepath.Join(config.BasePatternDir, file))
		}
		if !config.Repeat {
			break
		}
	}
}

func playFile(filename string) {
	ctx, ready, err := oto.NewContext(44100, 1, 2)
	if err != nil {
		fmt.Printf("Error initializing audio: %v\n", err)
		return
	}
	<-ready

	playToneFile(ctx, filename)
}

func playPattern(pattern string) {
	ctx, ready, err := oto.NewContext(44100, 1, 2)
	if err != nil {
		fmt.Printf("Error initializing audio: %v\n", err)
		return
	}
	<-ready

	commands, err := ParseToneCommands(pattern)
	if err != nil {
		fmt.Printf("Error parsing pattern: %v\n", err)
		return
	}

	executeCommands(ctx, commands)
}

func playWithConfig(configPath string) {
	config, err := loadConfigFromPath(configPath)
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		return
	}

	files, err := getToneFiles(config.BasePatternDir)
	if err != nil || len(files) == 0 {
		fmt.Printf("No tone files found in %s\n", config.BasePatternDir)
		return
	}

	// Sort files if needed
	if config.Sort == "asc" {
		sort.Strings(files)
	} else if config.Sort == "desc" {
		sort.Sort(sort.Reverse(sort.StringSlice(files)))
	}

	ctx, ready, err := oto.NewContext(44100, 1, 2)
	if err != nil {
		fmt.Printf("Error initializing audio: %v\n", err)
		return
	}
	<-ready

	for {
		for _, file := range files {
			playToneFile(ctx, filepath.Join(config.BasePatternDir, file))
		}
		if !config.Repeat {
			break
		}
	}
}

func playTestSounds() {
	ctx, ready, err := oto.NewContext(44100, 1, 2)
	if err != nil {
		fmt.Printf("Error initializing audio: %v\n", err)
		return
	}
	<-ready

	fmt.Println("Playing test sounds...")

	// Play some short test sounds
	playTone(ctx, 440, 200*time.Millisecond, Sine, 1.0) // A4 sine wave
	time.Sleep(100 * time.Millisecond)
	playTone(ctx, 523, 200*time.Millisecond, Square, 1.0) // C5 square wave
	time.Sleep(100 * time.Millisecond)
	playTone(ctx, 659, 200*time.Millisecond, Sawtooth, 1.0) // E5 sawtooth wave
	time.Sleep(100 * time.Millisecond)
	playNoise(ctx, 200*time.Millisecond, 0.5) // Noise

	fmt.Println("Test sounds complete.")
}

func loadConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("json")

	// Add ~/.config/ton directory to search path
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("unable to get home directory: %w", err)
	}
	viper.AddConfigPath(filepath.Join(homeDir, ".config", "ton"))

	// Set default values
	viper.SetDefault("base_pattern_dir", "./pattern")
	viper.SetDefault("repeat", false)
	viper.SetDefault("sort", "no")

	// Enable environment variable support with TON_ prefix
	viper.SetEnvPrefix("TON")
	viper.AutomaticEnv()

	// Map config keys to environment variables
	viper.BindEnv("base_pattern_dir", "TON_BASE_PATTERN_DIR")
	viper.BindEnv("repeat", "TON_REPEAT")
	viper.BindEnv("sort", "TON_SORT")

	// Read configuration
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// Config file not found; using defaults and env vars
			fmt.Println("Config file not found, using defaults and environment variables")
		} else {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	return &config, nil
}

func loadConfigFromPath(configPath string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(configPath)

	// Set default values
	v.SetDefault("base_pattern_dir", "./pattern")
	v.SetDefault("repeat", false)
	v.SetDefault("sort", "no")

	// Read configuration
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("error reading config file %s: %w", configPath, err)
	}

	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	return &config, nil
}

func getToneFiles(dir string) ([]string, error) {
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var toneFiles []string
	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".tone") {
			toneFiles = append(toneFiles, file.Name())
		}
	}

	return toneFiles, nil
}

func playToneFile(ctx *oto.Context, filename string) {
	commands, err := ParseToneFile(filename)
	if err != nil {
		fmt.Printf("Error parsing file %s: %v\n", filename, err)
		return
	}

	executeCommands(ctx, commands)
}

func printHelp() {
	fmt.Println("ton - Tone Generation Tool")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  ton                              - Play tones from default config (~/.config/ton/config.json)")
	fmt.Println("  ton --play /path/to/file         - Play a specific tone file")
	fmt.Println("  ton --play \"tone pattern here\"   - Play a tone pattern string")
	fmt.Println("  ton --config /path/to/config     - Use specific config file")
	fmt.Println("  ton --test                       - Play short test sounds")
	fmt.Println("  ton --help                       - Show this help")
	fmt.Println()
	fmt.Println("Default behavior:")
	fmt.Println("  If config file exists AND base pattern directory exists with .tone files,")
	fmt.Println("  play them according to config settings.")
	fmt.Println("  If no files or no config, print this help.")
	fmt.Println()
	fmt.Println("Config file format (JSON):")
	fmt.Println("  {")
	fmt.Println("    \"base_pattern_dir\": \"./pattern\",")
	fmt.Println("    \"repeat\": false,")
	fmt.Println("    \"sort\": \"no\"")
	fmt.Println("  }")
	fmt.Println()
	fmt.Println("Environment variables (with TON_ prefix):")
	fmt.Println("  TON_BASE_PATTERN_DIR - Override base pattern directory")
	fmt.Println("  TON_REPEAT           - Override repeat setting (true/false)")
	fmt.Println("  TON_SORT             - Override sort setting (asc/desc/no)")
	fmt.Println()
	fmt.Println("Tone patterns can be separated with ';' or line breaks.")
}
