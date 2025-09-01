package main

import (
	"bufio"
	"bytes"
	"fmt"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hajimehoshi/oto/v2"
)

func ParseToneFile(filename string) ([]Command, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var content strings.Builder
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && !strings.HasPrefix(line, "#") {
			content.WriteString(line + " ")
		}
	}

	return ParseToneCommands(content.String())
}

func ParseToneCommands(input string) ([]Command, error) {
	// Replace semicolons and line breaks with spaces
	input = strings.ReplaceAll(input, ";", " ")
	input = strings.ReplaceAll(input, "\n", " ")

	tokens := strings.Fields(input)
	var commands []Command

	for i := 0; i < len(tokens); {
		switch tokens[i] {
		case "tone":
			if i+2 >= len(tokens) {
				return nil, fmt.Errorf("tone requires 2 parameters")
			}
			freq, err := parseFreq(tokens[i+1])
			if err != nil {
				return nil, err
			}
			duration, err := parseDuration(tokens[i+2])
			if err != nil {
				return nil, err
			}
			volume := 1.0 // default volume
			nextIndex := i + 3
			// Check for optional volume parameter
			if i+3 < len(tokens) {
				if v, err := strconv.ParseFloat(tokens[i+3], 64); err == nil && v >= 0 && v <= 1.0 {
					volume = v
					nextIndex = i + 4
				}
			}
			commands = append(commands, Command{Type: "tone", Freq: freq, Duration: duration, Wave: Sine, Volume: volume})
			i = nextIndex

		case "sine", "square", "sawtooth":
			if i+2 >= len(tokens) {
				return nil, fmt.Errorf("%s requires 2 parameters", tokens[i])
			}
			freq, err := parseFreq(tokens[i+1])
			if err != nil {
				return nil, err
			}
			duration, err := parseDuration(tokens[i+2])
			if err != nil {
				return nil, err
			}
			volume := 1.0 // default volume
			nextIndex := i + 3
			// Check for optional volume parameter
			if i+3 < len(tokens) {
				if v, err := strconv.ParseFloat(tokens[i+3], 64); err == nil && v >= 0 && v <= 1.0 {
					volume = v
					nextIndex = i + 4
				}
			}
			var wave WaveType
			switch tokens[i] {
			case "sine":
				wave = Sine
			case "square":
				wave = Square
			case "sawtooth":
				wave = Sawtooth
			}
			commands = append(commands, Command{Type: "wave", Freq: freq, Duration: duration, Wave: wave, Volume: volume})
			i = nextIndex

		case "noise":
			if i+1 >= len(tokens) {
				return nil, fmt.Errorf("noise requires 1 parameter")
			}
			duration, err := parseDuration(tokens[i+1])
			if err != nil {
				return nil, err
			}
			volume := 1.0 // default volume
			nextIndex := i + 2
			// Check for optional volume parameter
			if i+2 < len(tokens) {
				if v, err := strconv.ParseFloat(tokens[i+2], 64); err == nil && v >= 0 && v <= 1.0 {
					volume = v
					nextIndex = i + 3
				}
			}
			commands = append(commands, Command{Type: "noise", Duration: duration, Volume: volume})
			i = nextIndex

		case "delay":
			if i+1 >= len(tokens) {
				return nil, fmt.Errorf("delay requires 1 parameter")
			}
			duration, err := parseDuration(tokens[i+1])
			if err != nil {
				return nil, err
			}
			commands = append(commands, Command{Type: "delay", Duration: duration})
			i += 2

		case "loop", "repeat":
			if i+2 >= len(tokens) || tokens[i+2] != "{" {
				return nil, fmt.Errorf("%s syntax: %s COUNT { ... }", tokens[i], tokens[i])
			}
			count, err := strconv.Atoi(tokens[i+1])
			if err != nil {
				return nil, err
			}

			loopCommands, newI, err := parseBlock(tokens, i+3)
			if err != nil {
				return nil, err
			}

			commands = append(commands, Command{Type: "repeat", Count: count, Commands: loopCommands})
			i = newI

		case "parallel":
			if i+1 >= len(tokens) || tokens[i+1] != "{" {
				return nil, fmt.Errorf("parallel syntax: parallel { ... }")
			}

			parallelCommands, newI, err := parseBlock(tokens, i+2)
			if err != nil {
				return nil, err
			}

			commands = append(commands, Command{Type: "parallel", Commands: parallelCommands})
			i = newI

		default:
			i++
		}
	}

	return commands, nil
}

func parseBlock(tokens []string, start int) ([]Command, int, error) {
	braceCount := 1
	end := start
	for end < len(tokens) && braceCount > 0 {
		if tokens[end] == "{" {
			braceCount++
		} else if tokens[end] == "}" {
			braceCount--
		}
		end++
	}

	if braceCount > 0 {
		return nil, 0, fmt.Errorf("missing closing }")
	}

	blockContent := strings.Join(tokens[start:end-1], " ")
	blockCommands, err := ParseToneCommands(blockContent)
	if err != nil {
		return nil, 0, err
	}

	return blockCommands, end, nil
}

func parseFreq(s string) (float64, error) {
	if freq, exists := noteMap[s]; exists {
		return freq, nil
	}
	return strconv.ParseFloat(s, 64)
}

func parseDuration(s string) (time.Duration, error) {
	s = strings.TrimSuffix(s, "ms")
	ms, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	return time.Duration(ms) * time.Millisecond, nil
}

func executeCommands(ctx *oto.Context, commands []Command) {
	for _, cmd := range commands {
		switch cmd.Type {
		case "tone":
			playTone(ctx, cmd.Freq, cmd.Duration, Sine, cmd.Volume)
		case "wave":
			playTone(ctx, cmd.Freq, cmd.Duration, cmd.Wave, cmd.Volume)
		case "noise":
			playNoise(ctx, cmd.Duration, cmd.Volume)
		case "delay":
			time.Sleep(cmd.Duration)
		case "repeat":
			for i := 0; i < cmd.Count; i++ {
				executeCommands(ctx, cmd.Commands)
			}
		case "parallel":
			executeParallel(ctx, cmd.Commands)
		}
	}
}

func executeParallel(ctx *oto.Context, commands []Command) {
	var wg sync.WaitGroup

	for _, cmd := range commands {
		wg.Add(1)
		go func(c Command) {
			defer wg.Done()
			executeCommands(ctx, []Command{c})
		}(cmd)
	}

	wg.Wait()
}

func playTone(ctx *oto.Context, frequency float64, duration time.Duration, wave WaveType, volume float64) {
	sampleRate := 44100
	samples := int(float64(sampleRate) * duration.Seconds())
	data := make([]byte, samples*2)

	for i := 0; i < samples; i++ {
		var sample float64
		t := float64(i) / float64(sampleRate)

		switch wave {
		case Sine:
			sample = math.Sin(2 * math.Pi * frequency * t)
		case Square:
			if math.Sin(2*math.Pi*frequency*t) > 0 {
				sample = 1.0
			} else {
				sample = -1.0
			}
		case Sawtooth:
			sample = 2 * (frequency*t - math.Floor(frequency*t+0.5))
		}

		value := int16(sample * 32767 * volume)
		data[i*2] = byte(value)
		data[i*2+1] = byte(value >> 8)
	}

	player := ctx.NewPlayer(bytes.NewReader(data))
	player.Play()
	time.Sleep(duration)
	player.Close()
}

func playNoise(ctx *oto.Context, duration time.Duration, volume float64) {
	sampleRate := 44100
	samples := int(float64(sampleRate) * duration.Seconds())
	data := make([]byte, samples*2)

	for i := 0; i < samples; i++ {
		sample := rand.Float64()*2 - 1
		value := int16(sample * 32767 * volume)

		data[i*2] = byte(value)
		data[i*2+1] = byte(value >> 8)
	}

	player := ctx.NewPlayer(bytes.NewReader(data))
	player.Play()
	time.Sleep(duration)
	player.Close()
}
