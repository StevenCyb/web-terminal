# Web Terminal

A lightweight, modern web-based terminal emulator that gives you access to your local shell right from the browser. Built with Go and Xterm.js.

Disclaimer: This is a personal VibeCoding project and is not intended for production use.

## Features

- **Full PTY Support**: Uses standard shell (`$SHELL` or `zsh`) with typical terminal functionality.
- **WebSocket Streaming**: Near real-time I/O streaming between frontend and backend.
- **Auto-resizing**: Terminal size automatically adjusts to your browser window.
- **Custom Client Commands**: Built-in chat-like commands that affect the client locally (e.g., `/title`).

## Installation

As this project is built with Go, make sure you have [Go installed](https://go.dev/doc/install) on your system.

1. Clone or download the repository to your local machine.
2. Navigate to the project directory:
   ```bash
   cd web-terminal
   ```
3. Fetch the required Go dependencies (optional but recommended):
   ```bash
   go mod tidy
   ```

## Running the Server

Start up the terminal server by running:

```bash
go run main.go
```

By default, the server will bind to `127.0.0.1:8080`. This keeps the terminal access limited only to your local machine (a security best practice for web terminals). 

You can configure it to listen on another address or port by passing it as a command-line argument:
```bash
go run main.go 192.168.1.100:8080
```
*Note: Exposing a web terminal to the public internet network or binding to 0.0.0.0 without adequate authentication layers is extremely dangerous and highly discouraged.*

## Usage

1. Open your web browser and navigate to the binding address (default: [http://127.0.0.1:8080/](http://127.0.0.1:8080/)).
2. You will be instantly connected to a terminal session synced with your system's default shell!
3. Execute any CLI commands exactly as you would in a native terminal app (e.g., Terminal on Mac, iTerm, etc.).

### Custom Commands

The web terminal natively supports some custom pseudo-commands that apply locally in your browser. 
Type these right into the shell prompt and press `Enter`:

- **/title &lt;string&gt;** — Renames the browser tab title to `&lt;string&gt;`. Helpful when managing multiple terminal sessions across several tabs.
