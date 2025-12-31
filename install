#!/bin/bash
set -e

BINARY_NAME="sleeptime"
INSTALL_PATH="/usr/local/bin/$BINARY_NAME"
SERVICE_DIR="$HOME/.config/systemd/user"
SERVICE_FILE="$SERVICE_DIR/$BINARY_NAME.service"

echo "=== Sleeptime Installer ==="

# Build if binary doesn't exist
if [ ! -f "$BINARY_NAME" ]; then
    echo "Building $BINARY_NAME..."
    go build -o "$BINARY_NAME" .
fi

# Install binary system-wide
echo "Installing binary to $INSTALL_PATH (requires sudo)..."
sudo cp "$BINARY_NAME" "$INSTALL_PATH"
sudo chmod +x "$INSTALL_PATH"

# Create systemd user service directory
echo "Creating systemd user service..."
mkdir -p "$SERVICE_DIR"

# Create service file
cat > "$SERVICE_FILE" << 'EOF'
[Unit]
Description=Sleeptime notification daemon
After=graphical-session.target

[Service]
Type=simple
ExecStart=/usr/local/bin/sleeptime run
Restart=on-failure
Environment=DISPLAY=:0

[Install]
WantedBy=default.target
EOF

# Reload and enable service
echo "Enabling and starting service..."
systemctl --user daemon-reload
systemctl --user enable "$BINARY_NAME"
systemctl --user start "$BINARY_NAME"

echo ""
echo "=== Installation complete ==="
echo ""
echo "Commands:"
echo "  systemctl --user status $BINARY_NAME   - Check status"
echo "  systemctl --user stop $BINARY_NAME     - Stop daemon"
echo "  systemctl --user restart $BINARY_NAME  - Restart daemon"
echo "  journalctl --user -u $BINARY_NAME      - View logs"
echo "  $BINARY_NAME trigger                   - Test alarm"
echo ""
echo "The daemon will auto-start on login."
