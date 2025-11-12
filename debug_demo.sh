#!/bin/bash
# Delve debug session demo script
# This sends a sequence of debug commands to Delve and captures the output

cd /Users/sagarsalot/Desktop/BrowserStack

# Start Delve and pipe commands to it
(
  # Set breakpoint at main function
  echo "break main.main"
  sleep 0.5
  
  # Continue to the breakpoint
  echo "continue"
  sleep 1
  
  # Print the logFilePath variable
  echo "print logFilePath"
  sleep 0.5
  
  # Step into NewLogWatcher call
  echo "step"
  sleep 0.5
  
  # Print local variables
  echo "locals"
  sleep 0.5
  
  # Step again
  echo "step"
  sleep 0.5
  
  # Print goroutines
  echo "goroutines"
  sleep 0.5
  
  # Exit
  echo "exit"
) | dlv debug --allow-non-terminal-interactive=true
