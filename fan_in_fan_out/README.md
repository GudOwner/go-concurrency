# Fan-Out / Fan-In Pattern

A concurrency pattern used to build high-throughput data processing pipelines by multiplexing data across multiple channels.

## When to use
* **Data Processing Pipelines:** When a large stream of data needs to be broken down, processed concurrently, and aggregated back into a single stream.
* **Aggregating Slow Operations:** When fetching data from multiple independent external sources (e.g., querying multiple microservices or third-party APIs simultaneously) and combining the results into a single payload.

## Architecture

![Fan-Out Fan-In Architecture](./architecture.png)

* **Generator (Source):** Converts a discrete set of values into a readable channel.
* **Fan-Out (Distribute):** Multiple worker goroutines read from the same source channel simultaneously, distributing the workload. Each worker has its own dedicated output channel.
* **Fan-In (Merge):** A multiplexer function that combines multiple worker channels into a single unified channel using `sync.WaitGroup`.

## Implementation Details
* Every worker acts as an isolated factory: it creates its own output channel, writes results to it, and safely closes it upon completion.
* The `merge` function reads from an arbitrary number of channels (`...<-chan int`) concurrently by launching dedicated "copier" goroutines for each channel.
* Uses a separate background goroutine to wait for all copiers to finish (`wg.Wait()`) before safely closing the global output channel to prevent deadlocks.