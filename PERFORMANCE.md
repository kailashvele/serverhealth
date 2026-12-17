# Linux monitoring and Slack reliability

## Sampling

Each enabled metric runs in its own goroutine, starting immediately. Each loop
owns one ticker and one incident state. A slow webhook can delay its own
worker but leaves other metrics independent. There is no background counter
reset task or unbounded notification queue.

| Metric | Linux data source | Interpretation |
| --- | --- | --- |
| CPU | First line of /proc/stat, sampled twice one second apart | Busy fraction of the delta. Idle includes I/O wait. Guest time is already counted in user and nice. |
| Memory | /proc/meminfo | 100 × (MemTotal − MemAvailable) / MemTotal |
| Disk | statfs on / | Used blocks divided by used plus user-available blocks, rounded up like df |

Linux metric collection launches no child processes. CPU measures a one-second
window at each check. Short spikes between samples can go unnoticed. The
defaults remain 60 minutes for CPU and memory and 12 hours for disk. Consider
shorter intervals based on how quickly operators need to respond.

## Slack delivery

An acknowledged threshold alert opens an incident. Readings at or above the
threshold then stay quiet. The first reading below the threshold triggers a
recovery. A failed delivery leaves the previous state intact. Sampling continues
after the daily quota of five successful alerts per metric. Recovery messages
remain eligible. Local date changes reset the quota and preserve open incidents.

Transport failures, 429 and server errors allow up to two retries. Backoff
starts at one second and doubles. Retry-After can extend the wait within the
45-second delivery deadline. Each HTTP request has a ten-second timeout.
Stopping the monitor cancels sampling waits, requests and retry delays.
A timeout after Slack accepts a message can still cause a duplicate. State
is in memory and does not survive a restart.

Collection failures and webhook errors go to the service journal. This agent
does not detect its own host going offline. Use a separate heartbeat monitor
for that failure mode.

## Verification on Linux

Run the following from the project root on a host with Go and systemd.

```sh
go test -race ./...
go vet ./...
go build -o serverhealth .
```

The Linux tests read live counters with an empty PATH and launch a child
daemon with a temporary credential. The webhook tests use local HTTP servers.
CI also verifies the service definition with systemd-analyze.

For a deployment check, follow the README installation steps on a staging VM.
Inspect the journal after restart and reboot. Use a local webhook receiver and
a temporary threshold to check one alert, suppression and recovery. Compare
CPU, memory and disk readings with independent tools at the same time.
To measure resource savings, compare equal sample counts on the same host,
including child process CPU time and process launches. No performance
benchmark numbers are assumed here.
