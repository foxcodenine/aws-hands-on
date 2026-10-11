# Lesson 1: SSH needs the private key file, a security group rule for port 22,
# and a network path to the instance. ec2-user is Amazon Linux's default user.
# Restrict the key file first: chmod 400 my-key.pem
ssh -i "my-key.pem" ec2-user@192.0.2.1
