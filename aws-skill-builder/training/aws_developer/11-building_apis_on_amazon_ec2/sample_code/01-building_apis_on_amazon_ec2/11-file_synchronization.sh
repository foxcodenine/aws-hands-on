# Lesson 2, "File synchronization" tab.
# From your local machine
rsync -avz --exclude 'venv' --exclude '.git' \
  ./app/ ec2-user@192.0.2.1:/home/ec2-user/app/
