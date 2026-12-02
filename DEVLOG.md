## 8 November 2026
- Created a Go HTTP server with a `/work` endpoint.
- Added logging to measure how long the handler takes.
- Tested requests through the browser.
- Next session: give the endpoint simulated work and observe timing.

## 1 December 2026
- Added a repeatable CPU workload using chained SHA-256 calculations.
- Fixed the workload at 100,000 repetitions per request so future tests can vary traffic while keeping processing work consistent.
- Observed handler times of approximately 22–25 ms during manual browser testing.
- Added concise comments explaining workload and measurement decisions.
- Clarified that handler timing includes hashing and writing the response, but excludes the subsequent logging call.

## 2 December 2026
- Added a separate Go client in `cmd/loadtest/main.go` to send 10 requests sequentially.
- Designed client timing to include receiving the complete response.
- Reused one HTTP client to allow connection reuse and set a 10-second timeout per request.
- Added output showing each request’s number, HTTP status and elapsed time.
- Next session: run the sequential client, inspect its results, then introduce concurrent requests for comparison.