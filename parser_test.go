package main

import (
	"testing"
)

// Check correctness of incoming score parsing
func TestScoreParser(t *testing.T) {
	type Case struct {
		input  string
		output Score
	}
	data := [...]Case{
		{
			input:  "Wordle 771 3/6*\r\n\r\n⬛⬛⬛⬛🟩\r\n🟨🟩⬛⬛🟩\r\n🟩🟩🟩🟩🟩",
			output: Score{Game: "Wordle", Score: "3", GameNumber: "771", Hardmode: "*", Win: "Y"},
		},
		{
			input:  "Wordle 733 X/6\r\n\r\n🟨⬛⬛⬛⬛\r\n⬛🟩⬛🟨⬛\r\n⬛🟩⬛🟨🟩\r\n⬛🟩🟩🟩🟩\r\n⬛🟩🟩🟩🟩\r\n⬛🟩🟩🟩🟩",
			output: Score{Game: "Wordle", Score: "7", GameNumber: "733", Win: "N"},
		},
		{
			input:  "Wordle 1,327 4/6\n⬜🟩🟨⬜⬜\n⬜⬜🟨⬜⬜\n⬜⬜⬜⬜🟨\n🟩🟩🟩🟩🟩",
			output: Score{Game: "Wordle", Score: "4", GameNumber: "1,327", Win: "Y"},
		},
		{
			input:  "Daily Dordle 0597 4&6/7 🟨🟨⬜⬜⬜ 🟨⬜🟨⬜⬜ ⬜⬜⬜⬜⬜ ⬜⬜⬜⬜⬜ ⬜⬜🟨🟨⬜ ⬜⬜⬜⬜⬜ 🟩🟩🟩🟩🟩 ⬜🟨⬜⬜⬜ ⬛⬛⬛⬛⬛ ⬜🟩🟨🟩🟩 ⬛⬛⬛⬛⬛ 🟩🟩🟩🟩🟩 zaratustra.itch.io/dordle",
			output: Score{Game: "Daily Dordle", GameNumber: "0597", Score: "10", Win: "Y"},
		},
		{
			input:  "Daily Dordle 1112 X&X/7\n⬜⬜⬜⬜⬜ ⬜🟨🟨⬜⬜\n⬜🟨🟩⬜⬜ ⬜⬜⬜🟨⬜\n⬜⬜⬜⬜⬜ ⬜⬜⬜⬜⬜\n🟨⬜⬜⬜⬜ ⬜🟨⬜🟨⬜\n⬜⬜⬜⬜⬜ ⬜⬜⬜⬜⬜\n🟩⬜⬜🟨⬜ ⬜⬜⬜⬜⬜\n🟨⬜⬜🟩⬜ ⬜🟨⬜⬜⬜\nzaratustra.itch.io/dordle",
			output: Score{Game: "Daily Dordle", GameNumber: "1112", Score: "14", Win: "N"},
		},
		{
			input:  "Daily Octordle #553\r\n🔟7️⃣\r\n6️⃣8️⃣\r\n3️⃣5️⃣\r\n9️⃣🕚\r\nScore: 59",
			output: Score{Game: "Daily Octordle", Score: "59", GameNumber: "553", Win: "Y"},
		},
		{
			input:  "Daily Octordle #501\r\n6️⃣🟥\r\n5️⃣8️⃣\r\n3️⃣🟥\r\n🕐🔟\r\nScore: 73",
			output: Score{Game: "Daily Octordle", Score: "73", GameNumber: "501", Win: "N"},
		},
		{ // User text in middle of string (courtesy: Josh)
			input:  "Daily Octordle #1131 7️⃣🔟 5️⃣8️⃣ 🟥🟥 oof 🟥🕐 Score: 85",
			output: Score{Game: "Daily Octordle", Score: "85", GameNumber: "1131", Win: "N"},
		},
		{
			input:  "Daily Sequence Octordle #563 4️⃣5️⃣ 7️⃣8️⃣ 9️⃣🔟 🕚🕛 Score: 66",
			output: Score{Game: "Daily Sequence Octordle", Score: "66", GameNumber: "563", Win: "Y"},
		},
		{
			input:  "Connections \nPuzzle #51\n🟨🟨🟨🟨\n🟩🟩🟩🟩\n🟪🟪🟪🟪\n🟦🟦🟦🟦",
			output: Score{Game: "Connections", Score: "4", GameNumber: "51", Win: "Y"},
		},
		{
			input:  "Connections Puzzle #59 🟦🟦🟩🟦 🟦🟦🟦🟩 🟦🟦🟨🟩 🟦🟦🟪🟩",
			output: Score{Game: "Connections", Score: "7", GameNumber: "59", Win: "N"},
		},
		{
			input:  "Connections Puzzle #608 🟪🟨🟦🟦 🟪🟪🟪🟪 🟨🟦🟦🟦 🟩🟩🟩🟩 🟨🟨🟨🟨 🟦🟦🟦🟦",
			output: Score{Game: "Connections", Score: "6", GameNumber: "608", Win: "Y"},
		},
		{
			input:  "Connections Puzzle #613 🟨🟩🟨🟨 🟨🟨🟨🟨 🟦🟪🟦🟦 🟦🟪🟪🟦 🟩🟩🟩🟩 🟦🟪🟪🟦",
			output: Score{Game: "Connections", Score: "7", GameNumber: "613", Win: "N"},
		},
		{ // User text in middle of string (courtesy: Elly)
			input:  "Connections Puzzle #623 😢😂 🟪🟪🟦🟦 🟩🟩🟩🟩 🟨🟦🟨🟨 🟨🟨🟨🟨 🟪🟪🟦🟦 🟪🟪🟦🟪",
			output: Score{Game: "Connections", Score: "7", GameNumber: "623", Win: "N"},
		},
		{
			input:  "#Tradle #527 2/6 🟩🟩🟩🟩🟨 🟩🟩🟩🟩🟩 https://oec.world/en/tradle",
			output: Score{Game: "Tradle", Score: "2", GameNumber: "527", Win: "Y"},
		},
		{
			input:  "#Tradle #1072 X/6 🟩🟩🟩🟨⬜ 🟩🟩🟨⬜⬜ 🟩🟩🟩⬜⬜ 🟩🟩🟩🟩⬜ 🟩🟩🟩⬜⬜ 🟩🟩🟩⬜⬜ https://oec.world/en/games/tradle",
			output: Score{Game: "Tradle", Score: "7", GameNumber: "1072", Win: "N"},
		},
		{
			input:  "Strands #448\n“Get out the dust buster!”\n🔵💡🔵💡\n🔵💡🔵🟡\n💡🔵",
			output: Score{Game: "Strands", Score: "4", GameNumber: "448", Win: "Y"},
		},
		{
			input:  "Strands #449\n“Body language”\n💡🔵🔵🔵\n💡🔵🟡🔵\n🔵",
			output: Score{Game: "Strands", Score: "2", GameNumber: "449", Win: "Y"},
		},
		{
			input:  "🦡 Animal #770 🐮\nI figured it out in 9 guesses!\n🟧🟧🟧🟧🟩🟩🟩🟩🟩\n🔥 1 | Avg. Guesses: 6.9\n\nhttps://metazooa.com/\n#metazooa",
			output: Score{Game: "Animal", Score: "9", GameNumber: "770", Win: "Y"},
		},
		{
			input:  "🐹 Animal #772 🐃\nI was stumped by today's game!\n🟥🟥🟥🟥🟥🟥🟥🟥🟥🟥🟥🟧🟥🟥🟧🟧🟧🟥🟥🟥\n🔥 0 | Avg. Guesses: 0\n\nhttps://metazooa.com\n#metazooa",
			output: Score{Game: "Animal", Score: "20", GameNumber: "772", Win: "N"},
		},
		{
			input:  "Zip #175 | 0:11 🏁\nWith 1 backtrack 🛑\nlnkd.in/zip.",
			output: Score{Game: "Zip", Time: 11, GameNumber: "175", Win: "Y"},
		},
		{
			input:  "Zip #176 | 0:10 and flawless 🏁\nWith no backtracks 🟢\nlnkd.in/zip.",
			output: Score{Game: "Zip", Time: 10, GameNumber: "176", Win: "Y"},
		},
		{
			input:  "Zip #176 | 1:43 🏁\nlnkd.in/zip.",
			output: Score{Game: "Zip", Time: 103, GameNumber: "176", Win: "Y"},
		},
		{
			input:  "Mini Sudoku #28 | 0:54 and flawless ✏️\nThe classic game, made mini. Handcrafted by the originators of \"Sudoku.\"\nlnkd.in/minisudoku.",
			output: Score{Game: "Mini Sudoku", Time: 54, GameNumber: "28", Win: "Y"},
		},
		{
			input:  "Mini Sudoku #31 | 3:16 and flawless ✏️\nThe classic game, made mini. Handcrafted by the originators of \"Sudoku.\"\nlnkd.in/minisudoku.",
			output: Score{Game: "Mini Sudoku", Time: 196, GameNumber: "31", Win: "Y"},
		},
		{
			input:  "👑 Queens Ultimate - Daily Mini #275\n⏱️ 01:00.25 | 💎 Brilliant\n\n🟪🟪🟪🟧🟧🟧\n🟪🟪🟪🟧🟧🟧\n🟪🟪🟪🟪⬜🟧\n🟩🟦🟪🟥⬜🟧\n🟩🟦🟪🟥🟥🟧\n🟩🟩🟪🟪🟪🟪\n\nCan you beat my time?\nqueensultimate.com/",
			output: Score{Game: "Queens Ultimate - Daily Mini", Time: 60.25, GameNumber: "275", Win: "Y"},
		},
		{
			input:  "👑 Queens Ultimate - Daily Max #275\n⏱️ 03:10.07 | 💎 Brilliant\n\n🟪🟪🟪🟪🟪🟪\n🟦🟦🟪🟧🟪🟪\n🟦🟦🟧🟧🟪🟪\n🟥🟦🟧🟧🟧🟪\n🟥⬜⬜🟩🟩🟪\n🟥⬜🟩🟩🟩🟪\n\nCan you beat my time?\nqueensultimate.com/max",
			output: Score{Game: "Queens Ultimate - Daily Max", Time: 190.07, GameNumber: "275", Win: "Y"},
		},
		{
			input:  "Crossclimb #497 | 0:59 Fill order: 1️⃣ 2️⃣ 3️⃣ 4️⃣ 5️⃣ 🔼 🔽 🪜 lnkd.in/crossclimb.",
			output: Score{Game: "Crossclimb", Time: 59, GameNumber: "497", Win: "Y"},
		},
		{
			input:  "Crossclimb #496 | 1:21 Fill order: 2️⃣ 1️⃣ 3️⃣ 5️⃣ 4️⃣ 🔼 🔽 🪜 lnkd.in/crossclimb.",
			output: Score{Game: "Crossclimb", Time: 81, GameNumber: "496", Win: "Y"},
		},
		{
			input:  "Pinpoint #497 | 3 guesses 1️⃣ | 4% match 2️⃣ | 4% match 3️⃣ | 100% match 📌 lnkd.in/pinpoint.",
			output: Score{Game: "Pinpoint", Score: "3", GameNumber: "497"},
		},
		{
			input:  "Pinpoint #496 | 1 guess 1️⃣ | 100% match 📌 lnkd.in/pinpoint.",
			output: Score{Game: "Pinpoint", Score: "1", GameNumber: "496"},
		},
		{
			input:  "Queens #496 | 1:05 and flawless First 👑s: 🟧 ⬜ 🟦 lnkd.in/queens.",
			output: Score{Game: "Queens", Time: 65, GameNumber: "496", Win: "Y"},
		},
		{
			input:  "Tango #336 | 1:05 and flawless First 5 placements: 🟨🟨🟨🟨🟨🟨 🟨🟨🟨🟨🟨🟨 🟨🟨🟨🟨🟨🟨 5️⃣🟨4️⃣3️⃣1️⃣2️⃣ 🟨🟨🟨🟨🟨🟨 🟨🟨🟨🟨🟨🟨 lnkd.in/tango.",
			output: Score{Game: "Tango", Time: 65, GameNumber: "336", Win: "Y"},
		},
		{
			input:  "Gerrymandle #172\nWon the election in 7:33!\n💎🏆 Perfect game\n\nhttps://gerrymandle.com/day/172",
			output: Score{Game: "Gerrymandle", Time: 453, GameNumber: "172", Win: "Y"},
		},
		{
			input:  "Gerrymandle #170\nTied for first in 0:46.\n🔍 Used 3 hints\n\nhttps://gerrymandle.com/day/170",
			output: Score{Game: "Gerrymandle", Time: 46, GameNumber: "170", Win: "N"},
		},
		{
			input:  "Minute Cryptic - 9 December, 2026\n\"Slightly shifted what is budgeted after Q3 loss?\" (6)\n🟣🟣🟣🟣🟣🟣🟣🟣🟣\n🏆 0 hints – 2 under the community par (202,038 solvers so far).",
			output: Score{Game: "Minute Cryptic", GameNumber: "20261209", Score: "0", Win: "Y"},
		},
		{
			input:  "Minute Cryptic - 10 December, 2026\n\"Key striker taking Germany past Finland on the scoreboard?\" (6)\n⚪️⚪️🟣🟣🟣🟣🟣🟣🟣\n🤝 2 hints – matched the community par (103,508 solvers so far).\nhttps://www.minutecryptic.com/?utm_source=share",
			output: Score{Game: "Minute Cryptic", GameNumber: "20261210", Score: "2", Win: "Y"},
		},
		{
			input:  "Minute Cryptic - 11 December, 2026\"Flip from season to season on a podcast?\" (10)\n⚪️⚪️⚪️🟡🟡🟡🟣🟣🟣🟣🟣🟣🟣\n🏋 6 hints – 1 over the community par (166,670 solvers so far).\nhttps://www.minutecryptic.com/?utm_source=share",
			output: Score{Game: "Minute Cryptic", GameNumber: "20261211", Score: "6", Win: "Y"},
		},
	}
	for _, item := range data {
		score, err := ParseScoreFromContent(item.input)
		if err != nil {
			t.Fatalf(`TestScoreParser("%s") returned error: %v`, item.input, err)
		}
		if score.Game != item.output.Game {
			t.Fatalf("TestScoreParser [Game]\n%s\nReturned:\n%s\nExpected:\n%s", item.input, score.Game, item.output.Game)
		}
		if score.GameNumber != item.output.GameNumber {
			t.Fatalf("TestScoreParser [GameNumber]\n%s\nReturned:\n%s\nExpected:\n%s", item.input, score.GameNumber, item.output.GameNumber)
		}
		if score.Hardmode != item.output.Hardmode {
			t.Fatalf("TestScoreParser [Hardmode]\n%s\nReturned:\n%s\nExpected:\n%s", item.input, score.Hardmode, item.output.Hardmode)
		}
		if score.Score != item.output.Score {
			t.Fatalf("TestScoreParser [Score]\n%s\nReturned:\n%s\nExpected:\n%s", item.input, score.Score, item.output.Score)
		}
		if score.Time != item.output.Time {
			t.Fatalf("TestScoreParser [Time]\n%s\nReturned:\n%f\nExpected:\n%f", item.input, score.Time, item.output.Time)
		}
		if score.Win != item.output.Win {
			t.Fatalf("TestScoreParser [Win]\n%s\nReturned:\n%s\nExpected:\n%s", item.input, score.Win, item.output.Win)
		}
	}
}
