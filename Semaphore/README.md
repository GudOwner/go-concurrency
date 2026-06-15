# Semaphore Pattern

A concurrency pattern used to limit the number of goroutines that can access a specific resource or code block simultaneously.

## When to use
* **Rate limiting external resources:** When you need to protect a database (e.g., PostgreSQL connection pool), a file system, or a third-party API from being overwhelmed by too many concurrent requests.
* **Uncontrolled concurrency spikes:** When goroutines are spawned dynamically by external triggers (like incoming HTTP requests or bot events), but the execution of their critical sections must be restricted.

## Architecture

![Semaphore Architecture](./architecture.png)

* **Buffered Channel:** Acts as a turnstile. The capacity of the channel defines the maximum number of concurrent operations allowed.
* **Acquire Slot:** A goroutine sends an empty struct (`struct{}`) to the channel. If the channel is full, the goroutine blocks and waits.
* **Release Slot:** Once the critical work is finished, the goroutine reads from the channel, freeing up a slot for the next waiting goroutine.

## Implementation Details
* Implemented using a buffered channel of empty structures (`chan struct{}`). 
* `struct{}` is used because it occupies 0 bytes of memory, making it the most efficient way to build a pure counter in Go.
* Ensures strict compliance with data race safety by explicitly passing loop variables as arguments into goroutine closures.