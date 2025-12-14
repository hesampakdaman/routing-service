# routing-service
This application exposes a single endpoint to calculate driving routes from one source to multiple destinations using OSRM.

## Known limitations
- No local cache, every request calls OSRM.
- OSRM is an external dependency, if it is down or slow then this API may time out (timeout 10s).
- The OSRM demo server uses rate limits, requests with many destinations may timeout.
- Our implementation uses a rate-limited client-side of 10 req/s.
- Routes are fetched one request per destination, complexity scales linearly with number of destinations.
- The service returns partial results when at least one destination succeeds(if all destinations fail then an error is returned).

## Architecture
- Adapters: External dependencies (OSRM client, HTTP handlers).
- Bootstrap: Wires the application together.
- Core: Business logic and entities.
- Service: Orchestration logic.
- Tests: Integration tests and focused unit tests.

## Test strategy
Since this service contains limited domain logic, most tests is against the public HTTP API using a fake OSRM client.
There is one dedicated unit test for route sorting, as ordering by duration and distance is a core business requirement.

## Usage

### Running locally
Ensure you have outbound network access to http://router.project-osrm.org. Then run:

```sh
make run
```

### Docker
Make sure Docker and Docker Compose are installed, then run:
```sh
make docker-start
```

Stop the service:
```sh
make docker-stop
```

Clean up Docker resources (including volumes):
```sh
make docker-clean
```

## API examples

Assuming the app is running on `localhost:8080`.

### Get routes
Coordinates are provided in longitude,latitude order (as required by OSRM).

```sh
curl "http://localhost:8080/routes?src=13.388860,52.517037&dst=13.397634,52.529407&dst=13.428555,52.523219"
```

Response:
```JSON
{
  "source": "13.388860,52.517037",
  "routes": [
    { "destination": "13.397634,52.529407", "duration": 465.2, "distance": 1879.4 },
    { "destination": "13.428555,52.523219", "duration": 712.6, "distance": 4123 }
  ]
}
```
