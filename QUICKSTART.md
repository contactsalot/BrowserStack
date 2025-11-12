# VS Code Debugging Quick Start (5-Minute Setup)

## ⚡ TL;DR - Start Debugging Now

```bash
# Terminal 1: Open VS Code
cd /Users/sagarsalot/Desktop/BrowserStack
code .
```

```
Inside VS Code:
1. Click on parser.go (file explorer on left)
2. Click line number 171 (where "func main()" is) to set breakpoint
3. Press Cmd+Shift+D (opens Debug panel)
4. Click the green Play button (▶️)
5. Program pauses at breakpoint
6. Use F10 to step line-by-line
```

---

## 📍 Step-by-Step Screenshots

### Step 1: Set a Breakpoint
```
Left sidebar shows parser.go file content

Line 171:  func main() {
           ^ Click the line number 171 (left margin)

Result:    A RED DOT appears (🔴 breakpoint set)
```

### Step 2: Open Debug Panel
```
Press: Cmd + Shift + D

VS Code shows the DEBUG PANEL (left sidebar changes to debug controls)
```

### Step 3: Start Debugging
```
Debug Panel shows:
├─ Configuration dropdown: "Launch with Delve" (select this)
└─ Green Play button ▶️ (click this)

Program starts and pauses at the red breakpoint 🔴
The line with breakpoint turns YELLOW (highlighting current line)
```

### Step 4: Use Debug Controls
```
Debug Toolbar (top of editor):

[⏸] [▶️] [↷] [↓] [↑] [↻]

Press F10 repeatedly to step line-by-line through your code
```

---

## 🎮 Keyboard Shortcuts (Memorize These 3)

| Key | Action | Use When |
|-----|--------|----------|
| **F10** | Step Over | Move to next line (don't enter functions) |
| **F11** | Step Into | Move to next line AND enter function calls |
| **F5** | Continue | Resume running until next breakpoint |

**That's it!** These 3 shortcuts are 80% of debugging.

---

## 👁️ The Left Sidebar While Debugging

```
DEBUG (left sidebar)
├─ VARIABLES
│  ├─ Local              ← Your local variables (expand with ▶️)
│  │  ├─ logFilePath = "ApplicationLog.log"
│  │  └─ lw = { filePath, clients, mu, lastSize, ... }
│  └─ Global            ← Global variables
├─ WATCH                ← Expressions you want to monitor
├─ CALL STACK           ← Where you are in the call chain
├─ BREAKPOINTS          ← All breakpoints you've set
└─ LOADED SCRIPTS       ← All loaded Go files
```

---

## 🔍 Example: Debugging `main()` function

Starting state:
```go
171 | func main() {
172 |     logFilePath := "ApplicationLog.log"
173 |     lw := NewLogWatcher(logFilePath)
174 |     go lw.WatchFile()
```

**Action 1: Set breakpoint at line 171**
- Click on the `171` line number
- Red dot appears: 🔴

**Action 2: Start debugging (Cmd+Shift+D → ▶️)**
- Program pauses at line 171
- Line 171 turns YELLOW

```
171 | ➜ func main() {
    | ^ You are here (yellow highlight)
```

**Action 3: Press F10 (Step Over)**
- Moves to line 172

```
172 | ➜ logFilePath := "ApplicationLog.log"
    | ^ Now here
```

Variables panel shows (after F10):
```
VARIABLES
├─ logFilePath = "ApplicationLog.log"
```

**Action 4: Press F10 again**
- Moves to line 173

```
173 | ➜ lw := NewLogWatcher(logFilePath)
    | ^ Now here
```

**Action 5: Press F11 (Step Into)**
- Enters `NewLogWatcher()` function
- Jumps to line ~26

```
26  | ➜ func NewLogWatcher(path string) *LogWatcher {
    | ^ Now inside the function
```

**Action 6: Press Shift+F11 (Step Out)**
- Exits the function, back to `main()`
- Jumps back to line 173

```
173 | ➜ lw := NewLogWatcher(logFilePath)  (returned)
    | ^ Back to main()
```

**Action 7: Press F5 (Continue)**
- Program resumes running
- Will pause at next breakpoint (if any)
- Or runs to completion

---

## 💡 Pro Tips

### Tip 1: Multiple Breakpoints
```
Click on multiple line numbers to set several breakpoints
Then press F5 to jump between them instantly
```

### Tip 2: View Variables
```
While paused, click on variables in the code
The value appears in a tooltip at the top right
Or check the VARIABLES panel on the left
```

### Tip 3: Debug Console
```
Bottom panel shows "DEBUG CONSOLE"
While paused at breakpoint, you can type:

> logFilePath
"ApplicationLog.log"

> lw.filePath
"ApplicationLog.log"

> len(lw.clients)
0
```

### Tip 4: Conditional Breakpoint
```
Right-click on line number → "Add Conditional Breakpoint"
Enter condition: len(lw.clients) > 0
Breakpoint only pauses when condition is true
```

### Tip 5: Disable/Enable Breakpoint
```
Right-click on red breakpoint dot (🔴)
Select "Disable Breakpoint" to temporarily disable
Red dot becomes hollow: ◯
Re-enable anytime
```

---

## 🛠️ If Something Goes Wrong

| Problem | Solution |
|---------|----------|
| "Breakpoint not hit" | Restart VS Code and debugging |
| "Cannot find main module" | Run `code /Users/sagarsalot/Desktop/BrowserStack` from terminal |
| "Connection refused" | Ensure `go.mod` exists in project root |
| Debug console empty | Make sure you're paused at a breakpoint (yellow line) |
| Program hangs | Press the Stop button (⏹) to kill the debugger |

---

## 📋 5-Minute Checklist

- [ ] Open Terminal
- [ ] Run: `cd /Users/sagarsalot/Desktop/BrowserStack && code .`
- [ ] In VS Code, click on `parser.go` (file explorer)
- [ ] Click line number `171` to set breakpoint
- [ ] Press `Cmd + Shift + D` (open Debug panel)
- [ ] Click green `▶️` button
- [ ] Program pauses at breakpoint ✅
- [ ] Press `F10` to step to next line ✅
- [ ] Check VARIABLES panel to see values ✅
- [ ] Press `F11` to step into a function ✅
- [ ] Press `F5` to resume ✅

**Done! You're now debugging line-by-line.** 🎉

---

## Next Level: Common Debugging Tasks

### Debug the WebSocket Handler
```go
// Set breakpoint at line ~151 (inside makeLogHandler)
// Then connect to http://localhost:8080 in browser
// VS Code will pause when handler is called
```

### Debug the File Watcher
```go
// Set breakpoint at line ~59 (inside WatchFile loop)
// Modify ApplicationLog.log in another terminal
// Watch the file watcher detect changes
```

### Inspect Goroutines
```
While paused at breakpoint:
1. Look for GOROUTINES panel (left sidebar)
2. Click on different goroutines to inspect their stacks
3. Great for finding deadlocks
```

---

## Resources

- **Full Guide**: See `DEBUG_GUIDE.md` for detailed instructions
- **Delve Docs**: https://github.com/go-delve/delve
- **VS Code Go Extension**: https://github.com/golang/vscode-go

Happy debugging! 🚀
