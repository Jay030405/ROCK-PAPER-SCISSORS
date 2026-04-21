package rps

import (
	"math/rand"
	"time"
)

const (
	ROCK     = 0
	PAPER    = 1
	SCISSORS = 2
	// PLAYERWINS   = 1
	// COMPUTERWINS = 2
	// DRAW         = 3
)

type Round struct {
	Message        string `json:"message"`
	ComputerChoice string `json:"computer_choice"`
	RoundResult    string `json:"round_result"`
}

var loseMessage = []string{
	"Too Bad!",
	"Try Again!",
	"This is just not your day",
}

var drawMessage = []string{
	"Great minds think alike",
	"Uh oh.Try again.",
	"Npbody wins,but you can try again",
}

var winMessage = []string{
	"Good Job!",
	"Nice Work!",
	"You are a CHAMPION!!",
}

func PlayRound(playerValue int) Round {
	rand.Seed(time.Now().UnixNano())
	computerValue := rand.Intn(3)
	computerChoice := ""
	roundResult := ""
	//winner := 0

	switch computerValue {
	case ROCK:
		computerChoice = "Computer chose Rock"
		//break
	case PAPER:
		computerChoice = "Computer chose Paper"
		//break
	case SCISSORS:
		computerChoice = "Computer chose Scissors"
		//break
	default:
	}

	messageInt := rand.Intn(3)
	message := ""

	if playerValue == computerValue {
		roundResult = "Its a draw"
		//winner = DRAW
		message = drawMessage[messageInt]
	} else if playerValue == (computerValue+1)%3 {
		roundResult = "Player Wins"
		//winner = PLAYERWINS
		message = winMessage[messageInt]
	} else {
		roundResult = "Computer Wins"
		//winner = COMPUTERWINS
		message = loseMessage[messageInt]
	}

	var result Round
	result.Message = message
	result.ComputerChoice = computerChoice
	result.RoundResult = roundResult

	return result
}
