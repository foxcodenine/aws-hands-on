# Lesson 1, LocalStack tab: a local AWS cloud stack running in Docker. Unlike
# moto, it runs the services as real endpoints outside the test process.
# Dave's demo: current releases need an account and an auth token to start;
# he pins the last version that starts without one, and never "latest".
pip install localstack
localstack start
