# Circuit breaker: after enough failures, stop calling the service for a while (open), then test it (half open)
import time
from enum import Enum
from threading import Lock

class CircuitState(Enum):
    CLOSED = "closed"      # Normal operation
    OPEN = "open"          # Blocking requests
    HALF_OPEN = "half_open" # Testing recovery

class CircuitBreaker:
    # Circuit breaker implementation for service protection.
    
    def __init__(self, failure_threshold=5, recovery_timeout=60, success_threshold=3):
        self.failure_threshold = failure_threshold
        self.recovery_timeout = recovery_timeout
        self.success_threshold = success_threshold
        
        self.failure_count = 0
        self.success_count = 0
        self.last_failure_time = None
        self.state = CircuitState.CLOSED
        self.lock = Lock()
    
    def call(self, func, *args, **kwargs):
        # Execute function with circuit breaker protection.
        with self.lock:
            if self.state == CircuitState.OPEN:
                if self._should_attempt_reset():
                    self.state = CircuitState.HALF_OPEN
                    self.success_count = 0
                else:
                    raise CircuitBreakerOpenError("Circuit breaker is open")
            
            try:
                result = func(*args, **kwargs)
                self._on_success()
                return result
                
            except Exception as e:
                self._on_failure()
                raise e
    
    def _should_attempt_reset(self):
        # Check if enough time has passed to attempt reset.
        return (time.time() - self.last_failure_time) >= self.recovery_timeout
    
    def _on_success(self):
        # Handle successful operation.
        if self.state == CircuitState.HALF_OPEN:
            self.success_count += 1
            if self.success_count >= self.success_threshold:
                self.state = CircuitState.CLOSED
                self.failure_count = 0
        else:
            self.failure_count = 0
    
    def _on_failure(self):
        # Handle failed operation.
        self.failure_count += 1
        self.last_failure_time = time.time()
        
        if self.failure_count >= self.failure_threshold:
            self.state = CircuitState.OPEN

# Usage with external service calls
database_circuit_breaker = CircuitBreaker(failure_threshold=3, recovery_timeout=30)
payment_circuit_breaker = CircuitBreaker(failure_threshold=2, recovery_timeout=120)

def get_product_with_circuit_breaker(product_id):
    # Get product with database circuit breaker protection.
    try:
        return database_circuit_breaker.call(database.get_product, product_id)
    
    except CircuitBreakerOpenError:
        # Return cached data or graceful degradation
        return get_product_from_cache(product_id)
    
    except Exception as e:
        logger.error(f"Product lookup failed: {str(e)}")
        raise e

def process_payment_with_circuit_breaker(payment_data):
    # Process payment with circuit breaker protection.
    try:
        return payment_circuit_breaker.call(payment_service.process_payment, payment_data)
    
    except CircuitBreakerOpenError:
        # Queue payment for later processing
        queue_payment_for_retry(payment_data)
        return {'status': 'queued', 'message': 'Payment queued for processing'}
