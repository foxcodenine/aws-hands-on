# Build the image from the Dockerfile in this folder.
finch build . -t sampleapp:latest

# Run it locally: port 8000 on my machine goes to port 8000 in the container.
finch run --publish 8000:8000 sampleapp:latest
