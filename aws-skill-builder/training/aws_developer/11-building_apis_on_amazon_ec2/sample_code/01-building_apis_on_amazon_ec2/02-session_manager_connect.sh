# Lesson 1: Session Manager needs only the instance id - no key, no open port.
# The instance needs the SSM Agent, a role with AmazonSSMManagedInstanceCore,
# and outbound reach to the Systems Manager endpoints. The CLI also needs the
# Session Manager plugin, installed separately.
aws ssm start-session --target i-1234567890abcdef0
