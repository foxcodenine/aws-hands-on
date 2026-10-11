# Lesson 2: the instance in CDK, with the same user data as 04-user_data.sh.
# app.py
from aws_cdk import aws_ec2 as ec2

# Define user data script
user_data_script = ec2.UserData.for_linux()
user_data_script.add_commands(
    "dnf update -y",
    "dnf install -y python3 python3-pip git",
    "mkdir -p /home/ec2-user/app",
    "chown ec2-user:ec2-user /home/ec2-user/app"
)

instance = ec2.Instance(self, "MyInstance",
    instance_type=ec2.InstanceType("t3.micro"),
    machine_image=ec2.MachineImage.latest_amazon_linux2023(),
    vpc=vpc,
    vpc_subnets=ec2.SubnetSelection(subnet_type=ec2.SubnetType.PUBLIC),
    security_group=security_group,
    key_pair=ec2.KeyPair.from_key_pair_name(self, "MyKeyPair", "my-key-pair"),
    user_data=user_data_script
)
