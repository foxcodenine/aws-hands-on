# Both Fargate and EC2 will need shared resources such as the NAT gateway.
# This switch tells us whether either platform is selected.
locals {
  recommendations_on = var.recommendations_platform != "none"
}
