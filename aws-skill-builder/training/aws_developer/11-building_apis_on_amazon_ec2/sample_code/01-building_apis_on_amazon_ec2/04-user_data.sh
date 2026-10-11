#!/bin/bash
# Lesson 2: runs once, as root, at the instance's first boot (16 KB at most).
dnf update -y
dnf install -y python3 python3-pip git

# Create application directory
mkdir -p /home/ec2-user/app
chown ec2-user:ec2-user /home/ec2-user/app
