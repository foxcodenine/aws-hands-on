# Alert when a breaker opens, and send its state and failure count to CloudWatch as metrics
def monitor_circuit_breaker_health():
    # Monitor circuit breaker states and send alerts.
    circuit_breakers = {
        'database': database_circuit_breaker,
        'payment_service': payment_circuit_breaker,
        'search_service': search_circuit_breaker
    }
    
    for service_name, breaker in circuit_breakers.items():
        if breaker.state == CircuitState.OPEN:
            send_alert(f"Circuit breaker OPEN for {service_name}")
            
        elif breaker.state == CircuitState.HALF_OPEN:
            logger.info(f"Circuit breaker testing recovery for {service_name}")
        
        # Log metrics for monitoring dashboard
        log_circuit_breaker_metrics(service_name, breaker)

def log_circuit_breaker_metrics(service_name, breaker):
    # Log circuit breaker metrics for monitoring.
    metrics = {
        'service': service_name,
        'state': breaker.state.value,
        'failure_count': breaker.failure_count,
        'success_count': breaker.success_count,
        'timestamp': time.time()
    }
    
    # Send to CloudWatch or monitoring system
    cloudwatch = boto3.client('cloudwatch')
    cloudwatch.put_metric_data(
        Namespace='ProductAPI/CircuitBreakers',
        MetricData=[
            {
                'MetricName': 'CircuitBreakerState',
                'Dimensions': [{'Name': 'Service', 'Value': service_name}],
                'Value': 1 if breaker.state == CircuitState.OPEN else 0,
                'Unit': 'Count'
            },
            {
                'MetricName': 'FailureCount',
                'Dimensions': [{'Name': 'Service', 'Value': service_name}],
                'Value': breaker.failure_count,
                'Unit': 'Count'
            }
        ]
    )
