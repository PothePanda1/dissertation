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

## 28 December 2026
- Moved the existing HTTP server into `cmd/inventory/main.go` to establish an independent Inventory service.
- Changed the endpoint from `/work` to `/inventory` and the listening port from `8080` to `8081`.
- Preserved the existing CPU workload, response format and handler timing.
- Updated the sequential testing client to send requests directly to Inventory.
- Added an automated handler test using `net/http/httptest` to verify the HTTP status and response body against the original implementation.
- Verified that the response remained identical and all 10 sequential requests returned HTTP 200.
- Next session: introduce the Catalogue service and establish HTTP communication between Catalogue and Inventory.

## 29 December 2026
- Added `GET /catalogue` on port `8080` and redirected the sequential client to Catalogue.
- Reused an `http.Client` with a five-second timeout and linked each Inventory request to the incoming request context.
- Disabled redirects and read the full Inventory response before returning success.
- Tested the downstream method, path and call count, non-200 responses and incomplete response bodies.
- Verified that both services returned identical responses and 10 successful client requests produced 10 Inventory calls.
- Distinguished Inventory timeouts (`504`) from connection failures (`502`) in Catalogue.
- Checked for cancellation every 1,024 hashes in `doWork` and preserved the original response for completed requests.
- Reproduced an automatic GET retry on a reused connection and disabled HTTP connection reuse on both hops. Fresh connections add setup overhead.
- Verified cancellation, stalled headers and bodies, and recovery after restarting Inventory without restarting Catalogue.
- Disabled redirects in the load client. Verified that 10 requests returned `302` without contacting the redirect target.
- Added independent `GET /health` endpoints to Catalogue and Inventory. Verified that probes bypassed both work handlers.
- Observed `200` from Catalogue's `/health` while `/catalogue` returned `502` with Inventory offline and `504` when it stalled.
- Next session: measure request outcomes and latency separately from health checks.

## 1 January 2027
- Recorded one result per client attempt, including failures and cancellations. Kept HTTP status separate from the outcome so incomplete responses counted as failures.
- Timed Catalogue handlers and Inventory calls separately. Measured Inventory processing around `doWork`, excluding response writing.
- Used `atomic.Int64` to count outstanding Catalogue requests and active Inventory work. Verified that overlapping requests drained to zero and `/health` produced no workload records.
- Passed repeated tests and `go test -race -count=1 ./...`. Verified 10 results per live client run with Catalogue offline, Inventory offline and both services running.
- Excluded local log writes from the timers. Logging can still delay response delivery and subsequent requests.
- Next session: introduce configurable concurrent requests in the load client.
