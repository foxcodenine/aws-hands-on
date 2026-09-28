# Retry only retryable errors, waiting longer each time (1s, 2s, 4s...) plus a little randomness
import time
import random
from functools import wraps

def retry_with_exponential_backoff(max_retries=3, base_delay=1, max_delay=60):
    # Decorator for implementing exponential backoff retry logic.
    def decorator(func):
        @wraps(func)
        def wrapper(*args, **kwargs):
            for attempt in range(max_retries + 1):
                try:
                    return func(*args, **kwargs)
                
                except RetryableError as e:
                    if attempt == max_retries:
                        logger.error(f"Max retries ({max_retries}) exceeded for {func.__name__}")
                        raise e
                    
                    # Calculate delay with exponential backoff and jitter
                    delay = min(base_delay * (2 ** attempt), max_delay)
                    jitter = random.uniform(0, delay * 0.1)  # Add 10% jitter
                    total_delay = delay + jitter
                    
                    logger.warning(f"Attempt {attempt + 1} failed for {func.__name__}, retrying in {total_delay:.2f}s")
                    time.sleep(total_delay)
                
                except PermanentError as e:
                    logger.error(f"Permanent error in {func.__name__}: {str(e)}")
                    raise e
            
        return wrapper
    return decorator

# Usage example
@retry_with_exponential_backoff(max_retries=3, base_delay=2)
def update_product_inventory(product_id, quantity_change):
    # Update product inventory with retry logic.
    try:
        # Attempt database update
        result = database.update_inventory(product_id, quantity_change)
        return result
        
    except DatabaseTimeoutError:
        raise RetryableError("Database timeout during inventory update")
        
    except ProductNotFoundError:
        raise PermanentError(f"Product {product_id} not found")
        
    except InsufficientInventoryError:
        raise PermanentError("Insufficient inventory for requested change")
