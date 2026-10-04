# Decorrelated jitter: each wait is based on the previous one. Controlled randomness with growth
wait_time = random.uniform(base_delay, previous_delay * 3)
