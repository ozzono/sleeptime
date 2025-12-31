package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	appName = "sleeptime"
)

var (
	pidFile    string
	logFile    string
	ignoreLock bool
)

func init() {
	flag.BoolVar(&ignoreLock, "ignore-lock", false, "ignore locked screen when triggering the alarm")
	runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
	if runtimeDir == "" {
		runtimeDir = "/tmp"
	}
	pidFile = filepath.Join(runtimeDir, appName+".pid")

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
	flag.Parse()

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

func logRuntime(level, message string) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("[%s] [%s] %s\n", timestamp, level, message)
}

func triggerAlarm() {
	if !ignoreLock && isScreenLocked() {
		fmt.Println("Screen is locked. Alarm not triggered.")
		logRuntime("WARN", "Screen is locked. Alarm not triggered.")
		return
	}

	fmt.Println("Alarm triggered manually")
	logRuntime("SUCCESS", "Alarm triggered manually")
	notify("Alarm triggered manually")
}

func startDaemon() {
	if pid := readPID(); pid != 0 {
		if processExists(pid) {
			fmt.Printf("Daemon already running (PID: %d)\n", pid)
			logRuntime("INFO", fmt.Sprintf("Daemon already running (PID: %d)", pid))
			return
		}
		os.Remove(pidFile)
	}

	executable, err := os.Executable()
	if err != nil {
		log.Fatalf("Failed to get executable path: %v", err)
	}

	cmd := exec.Command(executable, "run")
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.Stdin = nil
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true,
	}

	if err := cmd.Start(); err != nil {
		log.Fatalf("Failed to start daemon: %v", err)
	}

	fmt.Printf("Daemon started (PID: %d)\n", cmd.Process.Pid)
	logRuntime("SUCCESS", fmt.Sprintf("Daemon started (PID: %d)", cmd.Process.Pid))
	fmt.Printf("Logs: %s\n", logFile)
}

func stopDaemon() {
	pid := readPID()
	if pid == 0 {
		fmt.Println("Daemon is not running")
		logRuntime("INFO", "Daemon is not running")
		return
	}

	process, err := os.FindProcess(pid)
	if err != nil {
		fmt.Println("Daemon is not running")
		logRuntime("INFO", "Daemon is not running")
		os.Remove(pidFile)
		return
	}

	if err := process.Signal(syscall.SIGTERM); err != nil {
		fmt.Printf("Failed to stop daemon: %v\n", err)
		logRuntime("ERROR", fmt.Sprintf("Failed to stop daemon: %v", err))
		return
	}

	for i := 0; i < 10; i++ {
		if !processExists(pid) {
			fmt.Println("Daemon stopped")
			logRuntime("SUCCESS", "Daemon stopped")
			os.Remove(pidFile)
			return
		}
		time.Sleep(100 * time.Millisecond)
	}

	process.Signal(syscall.SIGKILL)
	os.Remove(pidFile)
	fmt.Println("Daemon stopped (forced)")
	logRuntime("WARN", "Daemon stopped (forced)")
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
	logF, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer logF.Close()
	log.SetOutput(logF)
	log.SetFlags(log.LstdFlags)

	if err := os.WriteFile(pidFile, []byte(strconv.Itoa(os.Getpid())), 0644); err != nil {
		log.Fatalf("Failed to write PID file: %v", err)
	}
	defer os.Remove(pidFile)

	log.Println("Daemon started")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)

	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	var lastNotification time.Time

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

func isScreenLocked() bool {
	cmd := exec.Command("gdbus", "call", "--session", "--dest", "org.gnome.ScreenSaver", "--object-path", "/org/gnome/ScreenSaver", "--method", "org.gnome.ScreenSaver.GetActive")
	output, err := cmd.Output()
	if err != nil {
		logRuntime("ERROR", fmt.Sprintf("Failed to check screen lock status via GNOME: %v", err))
		return false
	}

	logRuntime("INFO", fmt.Sprintf("Screen lock status output (GNOME): %s", strings.TrimSpace(string(output))))
	return strings.Contains(string(output), "true")
}

func checkAndNotify(lastNotification *time.Time) {
	if isScreenLocked() {
		logRuntime("INFO", "Screen is locked. Notification will not be displayed.")
		return
	}

	now := time.Now()
	hour := now.Hour()
	minute := now.Minute()

	var interval int // interval in minutes, 0 means no notification

	switch {
	case hour >= 1 && hour < 22:
		interval = 0
	case hour == 22 || hour == 23:
		interval = 30
	case hour == 0:
		interval = 15
	case hour >= 1 || hour < 1:
		interval = 0
	}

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
	timeStr := time.Now().Format("15:04")
	fullMessage := fmt.Sprintf("[%s] %s", timeStr, message)

	log.Printf("NOTIFY: %s", fullMessage)

	exec.Command("notify-send", "-u", "critical", appName, fullMessage).Run()

	go flashRedScreen(500 * time.Millisecond)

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
	err = process.Signal(syscall.Signal(0))
	return err == nil
}
