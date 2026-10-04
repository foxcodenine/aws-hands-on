# Full jitter: a random wait between 0 and the exponential delay. Most spread, but can be very short
wait_time = random.uniform(0, exponential_delay)
