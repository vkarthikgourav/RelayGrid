## Worker Registration and Identity

### 1. Overview

RelayGrid uses a persistent worker identity system to uniquely identify each Worker Agent within the cluster.

Every worker automatically generates its identity during its first startup and stores it locally. The same identity is reused across subsequent restarts.

The Control Plane uses this identity to recognize workers, maintain their registration records, and prevent duplicate worker entries.

### 2. Worker Identity

Each Worker Agent must have a unique, automatically generated `worker_id`.

**Identity requirements:**

- A worker ID is generated automatically during the first startup.
- The generated ID is persisted in local storage.
- The same ID must be reused after normal restarts.
- Each worker instance must maintain its own identity storage.
- A worker must not silently generate a new identity if its identity file is missing or unreadable. It should handle this situation explicitly.
- A new identity is generated only when the worker is intentionally initialized as a new worker.

Example:

```text
Worker ID: worker-a8f31c
Name: linux-worker-01
```

The worker ID is the primary identifier. The human-readable name is optional and can be changed without changing the worker's identity.

### 3. Registration Information

When a Worker Agent starts, it registers itself with the Control Plane.

The registration request contains:

| Field | Description |
|---|---|
| `worker_id` | Persistent unique worker identifier |
| `name` | Optional human-readable worker name |
| `hostname` | Host machine name |
| `endpoint` | HTTP endpoint used by the Control Plane to contact the worker |
| `cpu_cores` | Number of CPU cores reported by the worker |
| `supported_tasks` | List of task types supported by the worker |

Example registration request:

```json
{
  "worker_id": "worker-a8f31c",
  "name": "linux-worker-01",
  "hostname": "machine-a",
  "endpoint": "http://localhost:8081",
  "cpu_cores": 4,
  "supported_tasks": [
    "prime_count"
  ]
}
```

### 4. Registration Endpoint

The Control Plane exposes an HTTP endpoint for worker registration.

**Proposed endpoint:**

`POST /workers/register`

The Worker Agent sends its registration information to this endpoint.

The Control Plane validates the registration request and responds with an appropriate success or error response.

### 5. Idempotent Registration

RelayGrid follows an update-existing-registration approach.

When the Control Plane receives a registration request:

1. It checks whether the supplied `worker_id` already exists.
2. If the ID is new, it creates a worker record.
3. If the ID already exists, it updates the existing worker record.
4. It must not create a second worker record for the same identity.

This makes registration idempotent and allows workers to restart without creating duplicate entries.

### 6. Worker Registration Lifecycle

The initial registration flow is:

1. Worker Agent starts.
2. It loads its persisted worker identity.
3. It collects its registration information.
4. It sends a registration request to the Control Plane.
5. The Control Plane validates the request.
6. The Control Plane creates or updates the worker record.
7. The Control Plane acknowledges registration.
8. The worker becomes eligible for job scheduling, subject to availability and task compatibility.

### 7. Design Considerations

- Worker identity must remain stable across normal restarts.
- Registration must not create duplicate records.
- The Control Plane remains the authority for worker registration records.
- The worker endpoint must be reachable by the Control Plane for push-based job dispatch.
- Re-registration must not automatically imply that an old worker process has stopped.

**Future consideration:** Multiple simultaneous processes using the same worker identity will require registration sessions or instance-generation identifiers. This will prevent an outdated worker process from interfering with a newer instance.

### 8. Initial MVP Scope

The initial implementation will support:

- Automatic worker ID generation.
- Persistent local identity storage.
- Worker registration through HTTP.
- Creation of new worker records.
- Updating existing worker records.
- Duplicate registration prevention.

Advanced authentication, registration leases, concurrent-instance protection, and heartbeat-based failure detection are deferred to later development milestones.

## Worker Registration and Availability

RelayGrid separates worker registration from worker availability.

**Registration** indicates that the Control Plane knows a worker and maintains its registration record.

**Availability** indicates whether a registered worker is currently eligible to receive new job assignments.

### Availability Rules

- A successfully registered worker is initially considered available, subject to successful registration and connectivity.
- A busy or capacity-constrained worker may be unavailable for new assignments.
- A disconnected worker remains registered but is marked unavailable.
- The Control Plane must not delete a worker's registration record merely because of a temporary disconnection.
- When a disconnected worker reconnects, it can register again using its existing worker ID.
- The Control Plane updates the existing worker record instead of creating a duplicate.

### Important Distinction

A registered worker is not necessarily available, and an available worker is not guaranteed to accept an assignment. The worker makes the final capacity decision when it receives an assignment request.


## Worker Heartbeat and Failure Detection

### 1. Purpose

RelayGrid uses periodic heartbeats to monitor worker connectivity and detect potentially disconnected workers.

### 2. Heartbeat Mechanism

- Each registered worker sends a heartbeat to the Control Plane every 5 seconds.
- The Control Plane records the timestamp of the most recently received heartbeat.
- Heartbeats indicate that the worker is communicating with the Control Plane.

### 3. Failure Detection

- If the Control Plane does not receive a heartbeat for 15 seconds, the worker is marked `UNAVAILABLE`.
- An unavailable worker is excluded from new job scheduling.
- Its registration record is retained.
- Missing heartbeats are treated as suspected connectivity or process failure, not definitive proof of a crash.

### 4. Automatic Recovery

When a worker resumes sending heartbeats:

- The Control Plane updates its last heartbeat timestamp.
- The worker can automatically become eligible for scheduling again.
- The worker must still satisfy registration and connectivity requirements.
- Actual execution capacity is determined by the worker when it receives an assignment.

### 5. Initial MVP Configuration

| Parameter | Value |
|---|---:|
| Heartbeat interval | 5 seconds |
| Failure detection timeout | 15 seconds |
| Recovery | Automatic |

These values are configurable design defaults and may be adjusted during testing.

### 6. Future Considerations

Heartbeat monitoring does not guarantee that an assigned job has completed or that a worker has stopped executing it. Assignment reconciliation and recovery will be handled separately.