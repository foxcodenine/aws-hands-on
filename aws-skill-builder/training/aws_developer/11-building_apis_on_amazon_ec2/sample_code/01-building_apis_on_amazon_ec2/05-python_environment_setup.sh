# Lesson 2: installing by hand over SSH (for development).
# Install Python and pip
sudo dnf install -y python3 python3-pip

# Create virtual environment
python3 -m venv venv
source venv/bin/activate

# Install application dependencies
pip install flask gunicorn boto3
