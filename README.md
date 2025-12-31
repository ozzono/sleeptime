# sleeptime

A daemon that reminds you to go to sleep with increasingly frequent alarms.

## Features

- Desktop notification
- Red fullscreen flash (X11)
- Alarm sound

## Schedule

| Time | Interval |
|------|----------|
| 22:00 | First notification |
| 22:00-23:59 | Every 30 min |
| 00:00-00:59 | Every 15 min |
| 01:00+ | Every 5 min |

## Build

Requires X11 development libraries:

```bash
# Debian/Ubuntu
sudo apt install libx11-dev

# Fedora
sudo dnf install libX11-devel
```

Build:

```bash
go build -o sleeptime .
```

## Usage

```bash
sleeptime start    # Start daemon
sleeptime stop     # Stop daemon
sleeptime status   # Check status
sleeptime logs     # View logs
sleeptime trigger  # Trigger alarm now
```

## Install

Run the install script:

```bash
./install.sh
```

This will:
1. Build the binary
2. Install to `/usr/local/bin/`
3. Create a systemd user service
4. Enable auto-start on login

## Systemd Commands

```bash
systemctl --user status sleeptime    # Check status
systemctl --user stop sleeptime      # Stop
systemctl --user restart sleeptime   # Restart
systemctl --user disable sleeptime   # Disable auto-start
journalctl --user -u sleeptime       # View logs
```

## Uninstall

```bash
systemctl --user stop sleeptime
systemctl --user disable sleeptime
rm ~/.config/systemd/user/sleeptime.service
sudo rm /usr/local/bin/sleeptime
```
