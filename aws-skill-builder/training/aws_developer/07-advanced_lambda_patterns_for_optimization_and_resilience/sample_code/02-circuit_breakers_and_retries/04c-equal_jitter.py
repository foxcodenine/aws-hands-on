# Equal jitter (the course's recommended default): half the exponential delay, plus a random part up to the other half
exponential_delay = base_delay * (2 ** attempt)
wait_time = (exponential_delay / 2) + random.uniform(0, exponential_delay / 2)
