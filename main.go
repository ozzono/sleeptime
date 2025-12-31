package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

const (
	appName = "sleeptime"
)

var (
	pidFile string
	logFile string
)

func init() {
	// Use XDG runtime dir or /tmp for pid file
	runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
	if runtimeDir == "" {
		runtimeDir = "/tmp"
	}
	pidFile = filepath.Join(runtimeDir, appName+".pid")

	// Use XDG state dir or ~/.local/state for logs
	stateDir := os.Getenv("XDG_STATE_HOME")
	if stateDir == "" {
		home, _ := os.UserHomeDir()
		stateDir = filepath.Join(home, ".local", "state")
	}
	logDir := filepath.Join(stateDir, appName)
	os.MkdirAll(logDir, 0755)
	logFile = filepath.Join(logDir, appName+".log")
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "start":
		startDaemon()
	case "stop":
		stopDaemon()
	case "status":
		statusDaemon()
	case "logs":
		showLogs()
	case "trigger":
		triggerAlarm()
	case "run":
		// Internal command - runs the actual daemon logic
		runDaemon()
	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Printf("Usage: %s <command>\n\n", appName)
	fmt.Println("Commands:")
	fmt.Println("  start   - Start the daemon")
	fmt.Println("  stop    - Stop the daemon")
	fmt.Println("  status  - Check daemon status")
	fmt.Println("  logs    - Show daemon logs")
	fmt.Println("  trigger - Trigger alarm now (for testing)")
}

func triggerAlarm() {
	notify("Alarm triggered manually")
}

func startDaemon() {
	// Check if already running
	if pid := readPID(); pid != 0 {
		if processExists(pid) {
			fmt.Printf("Daemon already running (PID: %d)\n", pid)
			return
		}
		// Stale PID file, remove it
		os.Remove(pidFile)
	}

	// Start the daemon as a background process
	executable, err := os.Executable()
	if err != nil {
		log.Fatalf("Failed to get executable path: %v", err)
	}

	cmd := exec.Command(executable, "run")
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.Stdin = nil
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true, // Create new session
	}

	if err := cmd.Start(); err != nil {
		log.Fatalf("Failed to start daemon: %v", err)
	}

	fmt.Printf("Daemon started (PID: %d)\n", cmd.Process.Pid)
	fmt.Printf("Logs: %s\n", logFile)
}

func stopDaemon() {
	pid := readPID()
	if pid == 0 {
		fmt.Println("Daemon is not running")
		return
	}

	process, err := os.FindProcess(pid)
	if err != nil {
		fmt.Println("Daemon is not running")
		os.Remove(pidFile)
		return
	}

	if err := process.Signal(syscall.SIGTERM); err != nil {
		fmt.Printf("Failed to stop daemon: %v\n", err)
		return
	}

	// Wait for process to exit
	for i := 0; i < 10; i++ {
		if !processExists(pid) {
			fmt.Println("Daemon stopped")
			os.Remove(pidFile)
			return
		}
		time.Sleep(100 * time.Millisecond)
	}

	// Force kill if still running
	process.Signal(syscall.SIGKILL)
	os.Remove(pidFile)
	fmt.Println("Daemon stopped (forced)")
}

func statusDaemon() {
	pid := readPID()
	if pid == 0 {
		fmt.Println("Daemon is not running")
		return
	}

	if processExists(pid) {
		fmt.Printf("Daemon is running (PID: %d)\n", pid)
	} else {
		fmt.Println("Daemon is not running (stale PID file)")
		os.Remove(pidFile)
	}
}

func showLogs() {
	file, err := os.Open(logFile)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("No logs yet")
			return
		}
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer file.Close()

	// Show last 50 lines
	content, _ := io.ReadAll(file)
	lines := splitLines(string(content))
	start := 0
	if len(lines) > 50 {
		start = len(lines) - 50
	}
	for _, line := range lines[start:] {
		fmt.Println(line)
	}
}

func splitLines(s string) []string {
	var lines []string
	var current string
	for _, r := range s {
		if r == '\n' {
			lines = append(lines, current)
			current = ""
		} else {
			current += string(r)
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

func runDaemon() {
	// Set up logging to file
	logF, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer logF.Close()
	log.SetOutput(logF)
	log.SetFlags(log.LstdFlags)

	// Write PID file
	if err := os.WriteFile(pidFile, []byte(strconv.Itoa(os.Getpid())), 0644); err != nil {
		log.Fatalf("Failed to write PID file: %v", err)
	}
	defer os.Remove(pidFile)

	log.Println("Daemon started")

	// Set up signal handling
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)

	// Create ticker for checking time every minute
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	// Track last notification time to avoid duplicate notifications
	var lastNotification time.Time

	// Check immediately on start
	checkAndNotify(&lastNotification)

	for {
		select {
		case <-ticker.C:
			checkAndNotify(&lastNotification)
		case sig := <-sigChan:
			log.Printf("Received signal: %v, shutting down", sig)
			return
		}
	}
}

func checkAndNotify(lastNotification *time.Time) {
	now := time.Now()
	hour := now.Hour()
	minute := now.Minute()

	var interval int // interval in minutes, 0 means no notification

	// Determine notification interval based on time
	switch {
	case hour >= 1 && hour < 22:
		// Between 1:00 AM and 22:00 - no notifications (daytime)
		interval = 0
	case hour == 22 || hour == 23:
		// 22:00-23:59 - every 30 minutes
		interval = 30
	case hour == 0:
		// 00:00-00:59 - every 15 minutes
		interval = 15
	case hour >= 1 || hour < 1:
		// After 1:00 AM - every 5 minutes (but this won't trigger due to first case)
		// This handles the edge case of exactly 1:00 AM
		interval = 0
	}

	// Special case: exactly 22:00 - first notification
	if hour == 22 && minute == 0 {
		if time.Since(*lastNotification) >= 1*time.Minute {
			notify("Time to prepare for bed! It's 22:00")
			*lastNotification = now
		}
		return
	}

	if interval == 0 {
		return
	}

	// Check if we should notify based on interval
	if minute%interval == 0 {
		if time.Since(*lastNotification) >= time.Duration(interval-1)*time.Minute {
			msg := formatMessage(hour, minute)
			notify(msg)
			*lastNotification = now
		}
	}
}

func formatMessage(hour, minute int) string {
	timeStr := fmt.Sprintf("%02d:%02d", hour, minute)

	switch {
	case hour == 22:
		return fmt.Sprintf("It's %s - Time to wind down!", timeStr)
	case hour == 23:
		return fmt.Sprintf("It's %s - You should be in bed soon!", timeStr)
	case hour == 0:
		return fmt.Sprintf("It's %s - It's past midnight! Go to sleep!", timeStr)
	default:
		return fmt.Sprintf("It's %s - GO TO SLEEP NOW!", timeStr)
	}
}

func notify(message string) {
	// Prepend current time to message
	timeStr := time.Now().Format("15:04")
	fullMessage := fmt.Sprintf("[%s] %s", timeStr, message)

	log.Printf("NOTIFY: %s", fullMessage)

	// Desktop notification
	exec.Command("notify-send", "-u", "critical", appName, fullMessage).Run()

	// Red screen flash using X11 (runs in parallel with sound)
	go flashRedScreen(500 * time.Millisecond)

	// Play sound (1 second max) - run synchronously so we don't exit early
	cmd := exec.Command("ffplay", "-nodisp", "-autoexit", "-t", "1", "-loglevel", "quiet", "/usr/share/sounds/freedesktop/stereo/alarm-clock-elapsed.oga")
	cmd.Run()
}

func readPID() int {
	data, err := os.ReadFile(pidFile)
	if err != nil {
		return 0
	}
	pid, err := strconv.Atoi(string(data))
	if err != nil {
		return 0
	}
	return pid
}

func processExists(pid int) bool {
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	// On Unix, FindProcess always succeeds, so we need to send signal 0
	err = process.Signal(syscall.Signal(0))
	return err == nil
}
