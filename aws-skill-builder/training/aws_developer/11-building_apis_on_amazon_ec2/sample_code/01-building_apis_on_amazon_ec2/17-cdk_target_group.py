# Lesson 4: a target group with the course's health check, and one instance in it.
from aws_cdk import aws_elasticloadbalancingv2 as elbv2
from aws_cdk import aws_elasticloadbalancingv2_targets as targets
from aws_cdk import Duration

# Create target group
target_group = elbv2.ApplicationTargetGroup(self, "MyTargetGroup",
    port=5000,
    protocol=elbv2.ApplicationProtocol.HTTP,
    vpc=vpc,
    health_check=elbv2.HealthCheck(
        path="/health",
        interval=Duration.seconds(30),
        timeout=Duration.seconds(5),
        healthy_threshold_count=2,
        unhealthy_threshold_count=3
    )
)

# Register instances with target group
target_group.add_target(targets.InstanceTarget(instance))
