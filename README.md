# Rock-Paper-Scissors Web Game

A simple web-based Rock-Paper-Scissors game built with Go for the backend and HTML/JavaScript for the frontend.

## Features

- Play Rock-Paper-Scissors against the computer
- Web interface with Bootstrap styling
- Real-time results via AJAX requests
- Random computer choices and varied messages

## Project Structure

- `main.go`: Main Go file that sets up the HTTP server and handles requests
- `rps/rps.go`: Go package containing the game logic
- `index.html`: HTML file for the game interface
- `go.mod`: Go module file

## Prerequisites

- Go 1.25.9 or later installed on your system

## Installation

1. Clone or download the project files to your local machine.
2. Navigate to the project directory.

## Running the Game

1. Open a terminal in the project directory.
2. Run the Go server:
   ```
   go run main.go
   ```
3. Open your web browser and go to `http://localhost:8080`.
4. Click on the Rock, Paper, or Scissors buttons to play!

## How to Play

- Choose Rock, Paper, or Scissors by clicking the corresponding button.
- The computer will randomly select its choice.
- The result of the round (win, lose, or draw) will be displayed along with a message.
- Play as many rounds as you like!

## Dependencies

- [Bootstrap 5.3.8](https://getbootstrap.com/) for styling (loaded via CDN)
- Standard Go libraries for HTTP server and JSON handling

## License

This project is open-source. Feel free to modify and distribute.