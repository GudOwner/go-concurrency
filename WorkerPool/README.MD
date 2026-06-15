# Worker Pool Pattern

A concurrency pattern that maintains a fixed number of workers (goroutines) executing tasks from a shared queue (channel).

## When to use
* **CPU-bound tasks:** When processing heavy computations, image/video resizing, or parsing huge files where spawning unlimited goroutines would degrade CPU performance via context switching.
* **Resource management:** When you need a predictable resource footprint (CPU/RAM) regardless of the incoming task volume.

## Architecture

![Worker Pool Architecture](./architecture.png)

* **Tasks Queue:** A channel that receives jobs to be processed.
* **Worker Pool:** A predefined number of goroutines running concurrently, constantly reading from the tasks queue.
* **Result Queue:** A channel where workers send successfully processed data.

## Implementation Details
* Uses a fixed number of worker goroutines initialized at the application startup.
* Avoids the overhead of creating and destroying goroutines for every single task.
* Safely closes the results channel once all tasks are processed using `sync.WaitGroup`.