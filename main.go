package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// --- LogWatcher struct (OOP Concept: holds all related state and methods) ---
type LogWatcher struct {
	filePath string                   // Path to the log file
	clients  map[*websocket.Conn]bool // Set of all connected clients
	mu       sync.Mutex               // Mutex to protect the clients map
	lastSize int64                    // Last known file size
}

// --- Method: Create a new LogWatcher instance ---
func NewLogWatcher(path string) *LogWatcher {
	return &LogWatcher{
		filePath: path,
		clients:  make(map[*websocket.Conn]bool),
		lastSize: 0,
	}
}

// --- Method: Add a client to the watcher ---
func (lw *LogWatcher) AddClient(conn *websocket.Conn) {
	lw.mu.Lock()
	lw.clients[conn] = true
	lw.mu.Unlock()
}

// --- Method: Remove a client from the watcher ---
func (lw *LogWatcher) RemoveClient(conn *websocket.Conn) {
	lw.mu.Lock()
	delete(lw.clients, conn)
	lw.mu.Unlock()
}

// --- Method: Send last 10 lines of log file efficiently ---
func (lw *LogWatcher) SendLastLines(conn *websocket.Conn, n int) {
	lines, err := tailNLines(lw.filePath, n)
	if err != nil {
		conn.WriteMessage(websocket.TextMessage, []byte("Error reading log file"))
		log.Printf("")
		return
	}
	for _, line := range lines {
		conn.WriteMessage(websocket.TextMessage, []byte(line))
	}
}

// --- Background file watcher: polls for new log lines and pushes updates ---
func (lw *LogWatcher) WatchFile() {
	for {
		time.Sleep(1 * time.Second)
		fi, err := os.Stat(lw.filePath)
		if err != nil {
			continue // file missing or can't stat
		}
		curSize := fi.Size()
		if curSize > lw.lastSize {
			// new data added!
			newLines, err := readNewLines(lw.filePath, lw.lastSize)
			if err == nil {
				lw.Broadcast(newLines)
			}
			lw.lastSize = curSize
		}
	}
}

// --- Method: Broadcast new lines to all connected clients ---
func (lw *LogWatcher) Broadcast(lines []string) {
	lw.mu.Lock()
	defer lw.mu.Unlock()
	for conn := range lw.clients {
		for _, line := range lines {
			conn.WriteMessage(websocket.TextMessage, []byte(line))
		}
	}
}

// --- Helper: Efficiently get last N lines, handling large file (O(n) from end) ---
func tailNLines(path string, n int) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Estimate file size and start from end
	fi, _ := file.Stat()
	var offset int64 = fi.Size()
	var buf []byte
	blockSize := int64(100)
	// Loop: read blocks from file end until enough lines found
	for linesCount := 0; linesCount < n && offset > 0; {
		if offset < blockSize {
			blockSize = offset
		}
		offset -= blockSize
		tmp := make([]byte, blockSize)
		file.Seek(offset, 0)
		file.Read(tmp)
		buf = append(tmp, buf...)
		linesCount = bytes.Count(buf, []byte("\n"))
	}
	// Split and return only last N
	allLines := bytes.Split(buf, []byte("\n"))
	var res []string
	for _, l := range allLines {
		res = append(res, string(l))
	}
	if len(res) > n {
		res = res[len(res)-n:]
	}
	return res, nil
}

// --- Helper: Read new lines from offset onwards (for updates) ---
func readNewLines(path string, offset int64) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	file.Seek(offset, 0)
	scanner := bufio.NewScanner(file)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, nil
}

// --- WebSocket Upgrader setup (needed for WebSocket endpoint) ---
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true }, // allow any client (CORS)
}

// --- HTTP handler: upgrades to WebSocket and manages per-client logic ---
func makeLogHandler(lw *LogWatcher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			http.Error(w, "WebSocket upgrade failed", 400)
			return
		}
		lw.AddClient(conn)
		defer lw.RemoveClient(conn)
		lw.SendLastLines(conn, 10) // send last 10 lines on connect

		// Keep connection open; exit only on error/close
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				break
			}
		}
	}
}

func main() {
	logFilePath := "ApplicationLog.log" // Your log file name
	lw := NewLogWatcher(logFilePath)
	go lw.WatchFile() // Background file watcher goroutine

	http.HandleFunc("/log", makeLogHandler(lw)) // WebSocket endpoint
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html") // serves web page
	})

	fmt.Println("Log watcher running on :8080")
	http.ListenAndServe(":8080", nil)
}
