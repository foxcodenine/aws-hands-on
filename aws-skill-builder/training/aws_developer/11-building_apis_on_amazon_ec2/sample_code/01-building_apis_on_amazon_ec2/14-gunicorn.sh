# Install Gunicorn
pip install gunicorn

# Run with multiple workers
# -w 4: 4 worker processes (adjust to the CPU cores); -b: bind to all
# interfaces on port 5000; app:app: the module and the Flask variable.
gunicorn -w 4 -b 0.0.0.0:5000 app:app
