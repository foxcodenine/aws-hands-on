# Lesson 2, "Git-based deployment" tab.
# Initial setup on Amazon EC2
git clone https://github.com/your-org/your-api.git
cd your-api
pip install -r requirements.txt

# Deploy updates
git pull origin main
pip install -r requirements.txt
sudo systemctl restart myapi
