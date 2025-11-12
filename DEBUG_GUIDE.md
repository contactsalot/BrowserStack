# VS Code Line-by-Line Debugging Guide for BrowserStack

This guide shows you how to debug your Go program (`parser.go`) line-by-line using VS Code with Delve.

## Prerequisites

✅ Already installed on your machine:
- Delve debugger (`dlv` v1.25.2)
- Go (v1.25.4)
- VS Code with Go extension

✅ Already configured:
- `.vscode/launch.json` with debug configurations
- `parser.go` (lowercase, valid Go source)
- `go.mod` and git repository initialized

---

## Method 1: Launch Debugging from VS Code (Easiest)

### Step 1: Open the Project in VS Code
```bash
cd /Users/sagarsalot/Desktop/BrowserStack
code .
```
This opens the project folder in VS Code.

### Step 2: Open `parser.go`
- Click on `parser.go` in the file explorer (left sidebar)
- Or press `Cmd+P` and type `parser.go`

### Step 3: Set a Breakpoint
- Click on the line number margin (left of the code) at line 171 (the `func main()` line)
- A red circle will appear, indicating a breakpoint is set
- You can also right-click on a line and select "Add Breakpoint"

**Example:**
```go
// Click on the line number 171 to set breakpoint here
171 | func main() {
172 |     logFilePath := "ApplicationLog.log"
173 |     lw := NewLogWatcher(logFilePath)
```

### Step 4: Start Debugging
- Open the Debug panel: Press `Cmd+Shift+D` (or click the bug icon in left sidebar)
- Click on the debug configuration dropdown at the top of the Debug panel
- Select **"Launch with Delve"** (or "Attach to Delve (headless)" if you started a headless server)
- Click the green **Play button** (▶️) to start debugging

**Visual:**
```
┌─────────────────────────────────────────┐
│  Debug Console (at bottom of screen)    │
│                                         │
│  Initializing debugger...               │
│  Listening on 127.0.0.1:2345            │
│  Breakpoint set at parser.go:171        │
└─────────────────────────────────────────┘
```

### Step 5: Program Hits Breakpoint
- The program will start and pause at your breakpoint (line 171)
- The line will be highlighted in yellow
- Execution pointer (➜) shows the current line

**Visual:**
```
171 | ➜ func main() {
172 |     logFilePath := "ApplicationLog.log"
173 |     lw := NewLogWatcher(logFilePath)
```

### Step 6: Debug Controls (Top of Debug Panel)

You'll see these controls in the debug toolbar:

```
[⏸] [▶️] [↷] [↓] [↑] [↻]
 │   │   │   │   │   │
 │   │   │   │   │   └─ Restart
 │   │   │   │   └───── Step out (exit current function)
 │   │   │   └───────── Step over (next line, don't enter functions)
 │   │   └───────────── Step into (enter function calls)
 │   └─────────────── Continue (resume until next breakpoint)
 └───────────────── Pause (pause if running)
```

**What each does:**

| Button | Keyboard | Action |
|--------|----------|--------|
| ▶️ Continue | `F5` | Resume execution until next breakpoint |
| ⏸ Pause | `F6` | Pause execution (if running async code) |
| ↷ Step Into | `F11` | Step to next line, **enter** function calls |
| ↓ Step Over | `F10` | Step to next line, **skip over** function calls |
| ↑ Step Out | `Shift+F11` | Jump out of current function to caller |
| ↻ Restart | `Cmd+Shift+F5` | Restart the debug session |

---

## Step-by-Step Walkthrough: Debugging `parser.go`

### Example 1: Step Through `main()` Function

1. **Set breakpoint at line 171** (`func main() {`)
2. **Start debugging** (green play button)
3. **Execution pauses at line 171**

```
171 | ➜ func main() {
172 |     logFilePath := "ApplicationLog.log"
```

4. **Press F10 (Step Over)** — moves to next line
```
172 |  ➜ logFilePath := "ApplicationLog.log"
```

5. **Press F10 again** — moves to line 173
```
173 |  ➜ lw := NewLogWatcher(logFilePath)
```

6. **Press F11 (Step Into)** — enters the `NewLogWatcher()` function
```
// Now inside NewLogWatcher function (around line 26)
26  | ➜ func NewLogWatcher(path string) *LogWatcher {
27  |       return &LogWatcher{
```

7. **Press F10** — step through the struct initialization
```
27  |  ➜ return &LogWatcher{
28  |         filePath: path,
29  |         clients:  make(map[*websocket.Conn]bool),
30  |         lastSize: 0,
```

8. **Press F11 (Step Into)** — if there's a function call, you enter it
9. **Press Shift+F11 (Step Out)** — jump back to the caller (`main()`)

---

### Example 2: View Variables While Debugging

On the left side of the Debug panel, you'll see:

```
VARIABLES
├── Local
│   ├── logFilePath = "ApplicationLog.log"
│   ├── lw = {filePath: "ApplicationLog.log", ...}
│   ├── path = "ApplicationLog.log" (if inside NewLogWatcher)
├── Global
└── Static
```

**Click on variables to expand and inspect:**
- `lw` → expand to see `filePath`, `clients`, `mu`, `lastSize`
- `clients` → expand to see the WebSocket connection map

---

### Example 3: Watch Expressions

1. In the **Watch** panel (below Variables), click **"+"**
2. Type a variable name, e.g., `logFilePath`
3. The watch expression will update as you step through code

```
WATCH
├── logFilePath = "ApplicationLog.log"
├── lw.filePath = "ApplicationLog.log"
└── len(lw.clients) = 0
```

---

### Example 4: Conditional Breakpoints

1. **Right-click on a line number** and select **"Add Conditional Breakpoint"**
2. Enter a condition, e.g., `len(lw.clients) > 0`
3. The breakpoint will only pause when the condition is true

**Example:**
```
// Break only when there are connected clients
Condition: len(lw.clients) > 0

173 | ◆ lw := NewLogWatcher(logFilePath)  // Red circle with diamond = conditional
```

---

### Example 5: Debug Console (Bottom Panel)

While paused at a breakpoint, use the **Debug Console** to evaluate expressions:

```
Debug Console
> logFilePath
"ApplicationLog.log"

> lw.filePath
"ApplicationLog.log"

> len(lw.clients)
0

> lw.lastSize
0
```

**Type any Go expression to see its value in real-time!**

---

## Method 2: Attach to Headless Delve Server

If you prefer to run Delve separately:

### Step 1: Start Delve Headless Server (Terminal)
```bash
cd /Users/sagarsalot/Desktop/BrowserStack
dlv debug --headless --listen=:2345 --api-version=2 --accept-multiclient
```

Output should show:
```
API server listening at: 127.0.0.1:2345
```

### Step 2: Attach from VS Code
- Press `Cmd+Shift+D`
- Select **"Attach to Delve (headless)"**
- Click the green play button
- VS Code will connect to the running Delve server

### Step 3: Set Breakpoints and Debug
- Now you can set breakpoints in VS Code and debug as normal
- The program runs in a separate terminal, but you control it from VS Code

---

## Common Debugging Scenarios

### Scenario 1: Debug the WebSocket Handler

1. Set a breakpoint inside `makeLogHandler()` (around line 151):
```go
151 | func makeLogHandler(lw *LogWatcher) http.HandlerFunc {
152 |     return func(w http.ResponseWriter, r *http.Request) {
```

2. Start the program (debug or normal `go run parser.go`)
3. Open a browser to `http://localhost:8080` to trigger the handler
4. VS Code will pause at the breakpoint

### Scenario 2: Debug the Log File Watcher

1. Set a breakpoint in `WatchFile()` (around line 59):
```go
59  | func (lw *LogWatcher) WatchFile() {
60  |     for {
61  |         time.Sleep(1 * time.Second)
```

2. Start debugging
3. Press F5 to continue (loop will keep running)
4. Modify `ApplicationLog.log` in another terminal to trigger the watcher

### Scenario 3: Debug the Tail Function

1. Set a breakpoint in `tailNLines()` (around line 89):
```go
89  | func tailNLines(path string, n int) ([]string, error) {
90  |     file, err := os.Open(path)
```

2. Start debugging
3. Step through and watch the file reading logic
4. Inspect `buf`, `offset`, `blockSize` in the Variables panel

---

## Tips & Tricks

### Keyboard Shortcuts (Faster Debugging)
```
F5              → Continue
F10             → Step Over
F11             → Step Into
Shift+F11       → Step Out
Cmd+Shift+F5    → Restart Debug
Cmd+Shift+D     → Open Debug Panel
```

### Multi-Step: Rapid Iteration
1. Set multiple breakpoints (Cmd+Click on line numbers)
2. Press F5 to jump between them
3. No need to restart

### View Call Stack
- **Call Stack** panel shows the chain of function calls that led to the current breakpoint
- Click any frame to jump to that location in the code

```
CALL STACK
├── main.main (parser.go:173)
├── runtime.main (proc.go:271)
└── runtime.goexit
```

### Stop/Disconnect
- Press the **Stop button** (square icon) in the debug toolbar
- Or press `Cmd+Shift+F5` twice

### Debug Multiple Goroutines
1. In the **Goroutines** panel (left side), you'll see all running goroutines
2. Click on a goroutine to inspect its stack and variables
3. Useful for finding deadlocks or race conditions

---

## Troubleshooting

### "Breakpoint not hit"
- ✅ Ensure code is compiled with debug symbols (don't use `-ldflags="-s -w"`)
- ✅ Check that the file being debugged matches the breakpoint location
- ✅ Restart VS Code and try again

### "Cannot find main module"
- ✅ Run VS Code from the project root: `code /Users/sagarsalot/Desktop/BrowserStack`
- ✅ Ensure `go.mod` exists in the project root
- ✅ Restart the debug session

### "Connection refused (127.0.0.1:2345)"
- ✅ Ensure headless Delve is running in another terminal
- ✅ Use `lsof -i :2345` to check if port 2345 is in use
- ✅ Kill it with `pkill -f "dlv debug"` and restart

### Debug Console Shows Nothing
- ✅ Ensure you're paused at a breakpoint (yellow highlight)
- ✅ Try typing a simple variable name like `logFilePath`
- ✅ Check Output panel for errors

---

## Next Steps

After mastering line-by-line debugging:
1. **Add breakpoints in helper functions** (`tailNLines`, `readNewLines`, `Broadcast`)
2. **Test WebSocket connections** by opening multiple browser tabs
3. **Watch for race conditions** using the goroutines panel
4. **Create a test file** (`parser_test.go`) and debug unit tests with `go test -debug`

---

## Quick Reference Card

```
┌──────────────────────────────────────────────────────────┐
│              VS CODE DEBUG QUICK REFERENCE               │
├──────────────────────────────────────────────────────────┤
│ ACTION                        KEYBOARD          BUTTON   │
├──────────────────────────────────────────────────────────┤
│ Set/Remove Breakpoint         Cmd+K Cmd+B       Click #  │
│ Continue (Resume)             F5                ▶️        │
│ Pause                         F6                ⏸        │
│ Step Over                     F10               ↓        │
│ Step Into                     F11               ↷        │
│ Step Out                      Shift+F11         ↑        │
│ Restart                       Cmd+Shift+F5      ↻        │
│ Stop Debugging                Cmd+Shift+D       ⏹        │
│ Open Debug Panel              Cmd+Shift+D       🐛        │
│ Run Code in Console           (type in console)          │
│ Toggle Breakpoint Enabled     (right-click BP)          │
│ Edit Breakpoint Condition     (right-click BP)          │
└──────────────────────────────────────────────────────────┘
```

---

## Summary

1. **Open project**: `code /Users/sagarsalot/Desktop/BrowserStack`
2. **Set breakpoint**: Click line number (e.g., line 171)
3. **Start debug**: Cmd+Shift+D → Select "Launch with Delve" → ▶️
4. **Step through**: Use F10 (step over) and F11 (step into)
5. **Inspect variables**: Check VARIABLES panel on the left
6. **Use Debug Console**: Type expressions while paused
7. **Continue**: Press F5 to resume

Enjoy debugging! 🚀
