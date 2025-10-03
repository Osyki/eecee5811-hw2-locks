# HW2: Locks and Threads

## Q1
If we removed the guard from the code, the new algorithm is not correct. The guard is necessary to ensure mutual exclusion when accessing and modifying the lock's internal state. Without the guard, multiple threads could simultaneously check and modify the lock's flag, leading to race conditions and potential deadlocks.

Example:
T1 executes line 16 and sees m->flag == 0, then gets preempted.
T2 executes line 16 and also sees m->flag == 0, then sets m->flag = 1 and proceeds.
T1 resumes and sets m->flag = 1, thinking it has acquired the lock, but T2 already holds it.

Another problem is that multiple threads could be added to the queue simultaneously without proper synchronization, leading to lost wake-ups or threads being skipped. 

In these cases, all 3 properties of locks (safety, liveness, and performance) could be violated.


## Q2

Setting line 12 to `lock->flag = lock->flag - 1;` is not correct. If a developer calls unlock more than once, the flag would become negative. There are now multiple states that the lock can be in (-1, -2, etc.), instead of having only two states: locked (1) and unlocked (0). Although the code will still preserve mutual exclusion, it violates the safety property of locks in terms of lock correctness. Thus causing potential issues in the program's logic and behavior by the developer.

## Q3

The implementation of compare-and-swap and ticket locks can be found in their respective folders `compare-and-swap-spin-lock` and `ticket-lock` written in Go. Each program includes an example usage in the `main` function, along with timing results to demonstrate their performance.

After testing both implementations, I found that the ticket lock generally performs better than the compare-and-swap lock. Ticket lock on average took about 56 seconds to run, whereas compare-and-swap took 1min 6seconds to run. This is because ticket lock provides a fair ordering of threads, ensuring that each thread gets its turn to acquire the lock in the order they requested it. Thus reducing the chance for starvation and improving overall throughput.

### Compilation and Execution

To compile each program (using Go), navigate to the respective directory and run:

```bash
    go build -o <lock-filename>.go
```

To execute the compiled program, run:
```bash
    ./<lock-filename>
```
Replace `<lock-filename>` with either `compare-and-swap` or `ticket-lock` depending on which implementation you want to run.

### Expected Output

When you run the program, you should see output similar to the following:
```
Thread:  0 Counter:  0
Thread:  2 Counter:  1
Thread:  1 Counter:  2
Thread:  3 Counter:  3
...
Thread:  7 Counter:  999999
Thread:  6 Counter:  1000000
Final counter value:  1000000
Expected counter value:  1000000
Execution time:  1m4.743322 seconds
```

### Libraries Used
- `"sync/atomic"`: For atomic operations
- `"time"`: For performance measurement
- `"fmt"`: For input and output operations
- `"sync"`: For synchronizing Goroutines