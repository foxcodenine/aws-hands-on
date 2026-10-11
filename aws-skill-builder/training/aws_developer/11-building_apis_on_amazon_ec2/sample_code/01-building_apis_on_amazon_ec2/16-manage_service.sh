# Reload systemd configuration
sudo systemctl daemon-reload

# Start the service
sudo systemctl start myapi

# Enable automatic start on boot
sudo systemctl enable myapi

# Check service status
sudo systemctl status myapi

# View logs
sudo journalctl -u myapi -f
