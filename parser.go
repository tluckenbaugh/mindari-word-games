package main

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Score struct {
	ID         string
	ChannelID  string
	Username   string
	Game       string
	GameNumber string
	Score      string
	Win        string
	Time       float64
	Hardmode   string
	Content    string
}

var ErrNotScore = errors.New("message is not a score")
var ErrNotDuration = errors.New("input is not a duration")
var parseDurationRegex = regexp.MustCompile(`(\d+):(\d+\.?\d*)`)
var parseMessageRegexes = []*regexp.Regexp{
	regexp.MustCompile(`(?s)(?P<game>Wordle) (?P<game_no>[\d,]+) (?P<score>\w)\/6(?P<hardmode>[*]?)`),
	regexp.MustCompile(`(?s)(?P<game>[A-Za-z ]*Dordle) (?P<game_no>\d+) (?P<left>\w)[&](?P<right>\w)\/7`),
	regexp.MustCompile(`(?s)(?P<game>[A-Za-z ]*Octordle) #(?P<game_no>\d+).*Score[:] (?P<score>\d+)`),
	regexp.MustCompile(`(?s)(?P<game>Connections).*Puzzle #(?P<game_no>\d+)`),
	regexp.MustCompile(`(?s)(?P<game>Tradle) #(?P<game_no>\d+).*(?P<score>[123456X])\/6`),
	regexp.MustCompile(`(?s)(?P<game>Strands) #(?P<game_no>\d+).*`),
	regexp.MustCompile(`(?s).*(?P<game>Animal) #(?P<game_no>\d+).*`),
	regexp.MustCompile(`(?s)(?P<game>Zip) #(?P<game_no>\d+) \| (?P<score>[\d:.]+).*`),
	regexp.MustCompile(`(?s)(?P<game>Mini Sudoku) #(?P<game_no>\d+) \| (?P<score>[\d:.]+).*`),
	regexp.MustCompile(`(?s)(?P<game>Crossclimb) #(?P<game_no>\d+) \| (?P<score>[\d:.]+).*`),
	regexp.MustCompile(`(?s)(?P<game>Pinpoint) #(?P<game_no>\d+) \| (?P<score>\d+).*`),
	regexp.MustCompile(`(?s)(?P<game>Queens) #(?P<game_no>\d+) \| (?P<score>[\d:.]+).*`),
	regexp.MustCompile(`(?s)(?P<game>Tango) #(?P<game_no>\d+) \| (?P<score>[\d:.]+).*`),
	regexp.MustCompile(`(?s)(?P<game>Queens Ultimate - Daily (?:Max|Mini)) #(?P<game_no>\d+)\n⏱️ (?P<score>[\d:.]+)`),
	regexp.MustCompile(`(?s)(?P<game>Gerrymandle) #(?P<game_no>\d+)\s*[A-Za-z ]+ (?P<score>[\d:.]+).*`),
	regexp.MustCompile(`(?s)(?P<game>Minute Cryptic) - (?P<game_no>\d{1,2} [A-Za-z]+, \d{4}).*?(?P<score>\d+) hints?`),
}

// Parse a score from a text message (string)
func ParseScoreFromContent(content string) (*Score, error) {
	lines := strings.Split(content, "\n")
	if len(lines) == 0 {
		return nil, fmt.Errorf("message content is blank")
	}
	game := ""
	game_no := ""
	hardmode := ""
	win := ""
	score_value := lines[0]
	duration := 0.0
	var captures map[string]string
	for _, re := range parseMessageRegexes {
		match := re.FindStringSubmatch(content)
		if match != nil {
			captures = make(map[string]string)
			names := re.SubexpNames()
			for i, name := range names {
				switch name {
				case "game":
					game = match[i]
				case "game_no":
					game_no = match[i]
				case "hardmode":
					hardmode = match[i]
				case "score":
					score_value = match[i]
				}
				captures[name] = match[i]
			}
			break // patterns
		}
	}
	switch {
	case game == "Wordle" || game == "Tradle":
		if score_value == "X" {
			score_value = "7"
			win = "N"
		} else {
			win = "Y"
		}
	case strings.Contains(game, "Dordle"):
		left := captures["left"]
		right := captures["right"]
		value := 0
		if left == "X" {
			value += 7
			win = "N"
		} else {
			left_value, _ := strconv.Atoi(left)
			value += left_value
		}
		if right == "X" {
			value += 7
			win = "N"
		} else {
			right_value, _ := strconv.Atoi(right)
			value += right_value
		}
		if win == "" {
			win = "Y"
		}
		score_value = strconv.Itoa(value)
	case strings.Contains(game, "Octordle"):
		if strings.Contains(content, "🟥") {
			win = "N"
		} else {
			win = "Y"
		}
	case game == "Connections":
		re := regexp.MustCompile("(?s)[🟨🟩🟪🟦]+")
		lines := re.FindAllString(content, 64)
		match := 0
		total := 0
		for _, line := range lines {
			if line == "🟨🟨🟨🟨" || line == "🟩🟩🟩🟩" || line == "🟪🟪🟪🟪" || line == "🟦🟦🟦🟦" {
				match++
			}
			total++
		}
		if match == 4 {
			win = "Y"
			score_value = strconv.Itoa(total)
		} else {
			win = "N"
			score_value = "7"
		}
	case game == "Strands":
		score_value = strconv.Itoa(strings.Count(content, "💡"))
		win = "Y"
	case game == "Animal":
		score_value = strconv.Itoa(strings.Count(content, "🟧") + strings.Count(content, "🟩") + strings.Count(content, "🟥"))
		if score_value == "20" {
			win = "N"
		} else {
			win = "Y"
		}
	case game == "Zip" || game == "Mini Sudoku" || game == "Crossclimb" || game == "Queens" || game == "Tango" || strings.Contains(game, "Queens Ultimate"):
		_duration, err := parseSecondsFromString(score_value)
		if err != nil {
			break
		}
		score_value = ""
		duration = _duration
		win = "Y"
	case game == "Gerrymandle":
		_duration, err := parseSecondsFromString(score_value)
		if err != nil {
			break
		}
		score_value = ""
		duration = _duration
		if strings.Contains(content, "Won") {
			win = "Y"
		} else {
			win = "N"
		}
	case game == "Minute Cryptic":
		t, err := time.Parse("2 January, 2006", game_no)
		if err != nil {
			return nil, err
		}
		game_no = t.Format("20060102")
		win = "Y"
	}
	if game == "" {
		score_value = ""
		game = "Unknown"
	}

	score := Score{
		Game:       game,
		GameNumber: game_no,
		Hardmode:   hardmode,
		Score:      score_value,
		Time:       duration,
		Win:        win,
		Content:    content,
	}
	return &score, nil
}

func parseSecondsFromString(input string) (float64, error) {
	match := parseDurationRegex.FindStringSubmatch(input)
	if match == nil {
		return 0, ErrNotDuration
	}
	minutes, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		return 0, err
	}
	seconds, err := strconv.ParseFloat(match[2], 64)
	if err != nil {
		return 0, err
	}
	total := minutes*60 + seconds
	return total, nil
}
