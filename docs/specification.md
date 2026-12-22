# RelayGrid — Technical Specification

**Version:** 1.0  
**Project status:** Design finalized; implementation pending  
**Target MVP:** December 31, 2026

---

## 1. Project Overview

RelayGrid is a lightweight, self-hosted distributed batch workload orchestration system designed for small engineering teams.

It allows a centralized Control Plane to accept computational jobs, schedule them across multiple independent Worker Agents, and track their execution and results.

The primary objective is to explore practical distributed systems concepts, including concurrency, networking, scheduling, worker coordination, failure detection, and job execution.

RelayGrid is not intended to be a Kubernetes replacement or a general-purpose container orchestration platform.

## 2. Problem Statement

Small engineering teams may have multiple computers with unused computational resources but lack a lightweight system to distribute computational workloads across them.

Running jobs manually on individual machines makes workload distribution, execution tracking, and resource coordination difficult.

RelayGrid addresses this by providing a centralized system that manages jobs and distributes them to registered workers.

## 3. Goals and Non-Goals

### 3.1 Goals

- Accept computational jobs through an HTTP API.
- Register and manage multiple workers.
- Distribute jobs across eligible workers.
- Execute supported batch tasks.
- Track job execution and results.
- Handle worker availability and local capacity.
- Develop a foundation for failure recovery and automatic retries.

### 3.2 Non-Goals

The initial project will not attempt to provide:

- Kubernetes-level orchestration.
- Arbitrary remote shell command execution.
- General-purpose long-running service management.
- GPU scheduling.
- Multi-region deployment.
- High availability through multiple Control Plane replicas.
- Production-grade container isolation.

## 4. Workload Model

RelayGrid will initially support distributed computational batch tasks.

A batch job is submitted, executed, and completed with a result.

### Initial workload: Prime Count

The first supported task type will be `prime_count`.

Example input:

```json
{
  "task_type": "prime_count",
  "input": {
    "limit": 1000000
  }
}
```

Expected result:

```json
{
  "prime_count": 78498
}
```

This workload is deterministic, CPU-oriented, and does not require external datasets or services.

Additional task types may be introduced later.

## 5. System Architecture

RelayGrid uses a centralized Control Plane and multiple independent Worker Agents.

### 5.1 Control Plane

The Control Plane is the central authority responsible for job management and worker coordination.

Its logical components are:

| Component | Responsibility |
|---|---|
| HTTP API Server | Receives user requests and exposes APIs |
| Job Manager | Creates jobs and manages lifecycle transitions |
| Scheduler | Selects workers and dispatches assignments |
| Worker Registry | Stores worker identities, capabilities, and availability |
| Job Store | Stores jobs and assignment records |

The Scheduler is an internal component of the Control Plane, not a separate service.

### 5.2 Worker Agent

Each Worker Agent runs as an independent Go process.

Its components are:

| Component | Responsibility |
|---|---|
| HTTP Server | Receives assignments and cancellation requests |
| Identity Manager | Loads or initializes persistent worker identity |
| Capacity Manager | Accepts or rejects assignments |
| Task Executor | Executes supported task handlers |
| Result Reporter | Reports execution events and results |
| Heartbeat Sender | Reports worker liveness |

### 5.3 Execution Flow

1. A user submits a job to the Control Plane.
2. The Job Manager creates a `PENDING` job.
3. The Scheduler selects an eligible registered worker.
4. The Control Plane sends an assignment to the worker.
5. The worker checks local capacity and accepts or rejects the assignment.
6. An accepted assignment is executed by the Task Executor.
7. The worker reports execution results.
8. The Control Plane validates the report and updates the job.
9. The user retrieves the job status and result through the API.

## 6. Communication Model

RelayGrid uses a **push-based communication model**.

The Control Plane actively sends assignments to workers.

### Initial Transport

- HTTP
- JSON payloads
- Go standard library `net/http`

gRPC may be considered in a later version.

### Networking Assumption

Workers must expose reachable HTTP endpoints so the Control Plane can contact them.

The initial development environment will use localhost and local-network communication.

NAT traversal and worker-initiated persistent connections are outside the initial scope.

## 7. Worker Identity and Registration

### 7.1 Worker Identity

Every worker receives an automatically generated, permanent worker ID.

The ID is stored locally in an identity file.

Example:

```text
worker-data/
└── worker-id
```

The ID must persist across normal restarts.

If the identity file is missing or unreadable, the worker must handle the condition explicitly. It must not silently generate a replacement identity during normal startup.

A new identity is generated only when intentionally initializing a new worker.

### 7.2 Registration

Endpoint:

`POST /api/v1/workers/register`

Example payload:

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

Registration fields:

- Worker ID
- Optional human-readable name
- Hostname
- Reachable HTTP endpoint
- CPU core count
- Supported task types

### 7.3 Re-registration

If a worker registers using an existing worker ID, the Control Plane updates the existing registration record.

The worker ID remains unchanged. Other registration details may be updated.

Registration and availability are separate concepts:

- Registered: the Control Plane has a worker record.
- Available: the worker is currently eligible for scheduling.

Disconnected or busy workers remain registered but may be unavailable.

Simultaneous processes using the same worker ID will require registration-session or generation safeguards in a later reliability milestone.

## 8. Worker Capacity Management

Workers independently decide whether they can accept an assignment.

The Control Plane does not initially maintain detailed live capacity reports.

When an assignment arrives:

1. The worker checks local capacity.
2. It atomically reserves an execution slot if capacity is available.
3. It accepts the assignment.
4. Otherwise, it rejects the assignment without starting execution.

Atomic reservation prevents concurrent requests from overcommitting worker capacity.

If a worker rejects an assignment, the Scheduler may try another eligible worker.

If no worker accepts, the job remains pending.

## 9. Worker Availability and Heartbeats

The initial heartbeat policy is:

- Heartbeat interval: 5 seconds.
- Availability timeout: 15 seconds without a heartbeat.

When the timeout is exceeded, the Control Plane marks the worker `UNAVAILABLE`.

The worker registration record is retained.

When heartbeats resume, the worker may become eligible for scheduling again, subject to its registration and availability checks.

A missed heartbeat indicates suspected failure or connectivity loss. It does not prove that an executing task has failed.

## 10. Job Lifecycle

A Job represents the user's requested computation.

A Job ID uniquely identifies it throughout its lifetime.

### 10.1 Job States

| State | Meaning |
|---|---|
| `PENDING` | Waiting for scheduling or retry |
| `ASSIGNED` | A worker accepted an assignment |
| `RUNNING` | The worker started execution |
| `CANCELLING` | Cancellation is in progress |
| `SUCCEEDED` | A valid successful result was accepted |
| `FAILED` | Permanent failure or retry exhaustion |
| `CANCELLED` | Cancellation was confirmed |

### 10.2 Job State Transitions

- `PENDING → ASSIGNED`: worker accepts assignment.
- `ASSIGNED → RUNNING`: worker reports execution start.
- `ASSIGNED → PENDING`: assignment is explicitly rejected before execution.
- `RUNNING → PENDING`: controlled retry after a confirmed recoverable failure.
- `RUNNING → SUCCEEDED`: valid result accepted.
- `RUNNING → FAILED`: permanent failure or retry exhaustion.
- `PENDING → CANCELLED`: cancellation before assignment.
- `ASSIGNED/RUNNING → CANCELLING`: cancellation requested.
- `CANCELLING → CANCELLED`: cancellation confirmed and no active execution remains.

Terminal states are `SUCCEEDED`, `FAILED`, and `CANCELLED`.

Terminal jobs cannot return to active states.

### 10.3 Job Invariants

1. Every job has a unique Job ID.
2. Only the Control Plane authoritatively changes job state.
3. Terminal job states are immutable.
4. A job can have multiple execution attempts.
5. Only one valid result can win the terminal transition.
6. Uncertain delivery must not be treated as confirmed rejection.

## 11. Assignment Lifecycle

An Assignment represents one execution attempt of a job on a particular worker.

Every assignment has a unique Assignment ID.

A job may have multiple assignments over time.

### 11.1 Assignment States

| State | Meaning |
|---|---|
| `OFFERED` | Assignment dispatched; response pending |
| `ACCEPTED` | Worker accepted |
| `RUNNING` | Execution started |
| `SUCCEEDED` | Worker reported success |
| `FAILED` | Worker reported failure |
| `REJECTED` | Worker rejected before execution |
| `CANCEL_REQUESTED` | Cancellation request sent |
| `CANCELLED` | Worker confirmed stopped |
| `CANCEL_UNCONFIRMED` | Cancellation could not be confirmed |
| `SUPERSEDED` | Another assignment won the job |

Each assignment records its Job ID, Assignment ID, Worker ID, attempt number, state, and relevant timestamps.

The Control Plane validates both Job ID and Assignment ID when receiving worker events or results.

Workers must handle duplicate delivery of the same accepted Assignment ID idempotently.

## 12. HTTP API Specification

All API endpoints use the `/api/v1` prefix.

### 12.1 Control Plane API

| Method | Endpoint | Purpose |
|---|---|---|
| `POST` | `/api/v1/jobs` | Submit a job |
| `GET` | `/api/v1/jobs` | List jobs |
| `GET` | `/api/v1/jobs/{job_id}` | Retrieve job status and result |
| `POST` | `/api/v1/jobs/{job_id}/cancel` | Request cancellation |
| `POST` | `/api/v1/workers/register` | Register or update a worker |
| `POST` | `/api/v1/workers/{worker_id}/heartbeat` | Receive heartbeat |
| `POST` | `/api/v1/assignments/{assignment_id}/accepted` | Receive acceptance |
| `POST` | `/api/v1/assignments/{assignment_id}/rejected` | Receive rejection |
| `POST` | `/api/v1/assignments/{assignment_id}/started` | Receive execution start |
| `POST` | `/api/v1/assignments/{assignment_id}/result` | Receive result or failure |

### 12.2 Worker API

Each worker hosts the following endpoints:

| Method | Endpoint | Purpose |
|---|---|---|
| `POST` | `/api/v1/assignments` | Receive an assignment |
| `POST` | `/api/v1/assignments/{assignment_id}/cancel` | Receive cancellation request |

### 12.3 HTTP Status Codes

| Status | Meaning |
|---|---|
| `200 OK` | Request successfully processed |
| `201 Created` | Resource created |
| `202 Accepted` | Request accepted for asynchronous processing |
| `400 Bad Request` | Invalid request |
| `404 Not Found` | Resource not found |
| `409 Conflict` | Invalid state transition or conflicting operation |
| `503 Service Unavailable` | Service temporarily unavailable |

### 12.4 Error Response Format

```json
{
  "error": {
    "code": "INVALID_JOB_INPUT",
    "message": "The task input is invalid."
  }
}
```

The API will use consistent error codes and messages.

## 13. Failure Handling and Recovery

Distributed communication can fail independently of task execution.

A lost HTTP response does not prove that the worker rejected or failed to receive an assignment.

### 13.1 Failure Scenarios

| Scenario | Expected behavior |
|---|---|
| Worker rejects assignment | Try another eligible worker |
| Worker has no capacity | Keep job pending and try another worker |
| Worker misses heartbeats | Mark unavailable |
| Assignment response is lost | Reconcile assignment outcome |
| Confirmed recoverable execution failure | Apply retry policy |
| Permanent task failure | Mark job failed |
| Duplicate result arrives | Validate assignment and terminal state |
| Concurrent valid results arrive | Atomically accept one |
| Cancellation cannot be confirmed | Retain unresolved assignment for reconciliation |

### 13.2 Assignment Reconciliation

When assignment delivery or execution outcome is uncertain, the Control Plane must reconcile before deciding whether another attempt is safe.

Assignment IDs allow the Control Plane and worker to identify individual attempts.

The system must not assume exactly-once execution.

A worker may complete computation and crash before reporting the result. Another worker may subsequently execute the same job.

RelayGrid aims for single-winner result acceptance, not guaranteed single execution.

### 13.3 Retry Policy

The global retry configuration is fixed initially.

- Maximum retries: 3.
- Maximum total attempts: 4.
- Backoff: exponential.
- Retry delays: 2 seconds, 4 seconds, and 8 seconds.
- Retry only confirmed recoverable failures.
- Permanent failures do not trigger retries.
- Exhausted retries result in `FAILED`.
- Uncertain outcomes require reconciliation before retry.

A retry creates a new Assignment ID while retaining the original Job ID.

Jitter may be added in a later version.

### 13.4 Cancellation Policy

- Pending jobs can be cancelled immediately.
- Active assignments receive cancellation requests.
- Cancellation is cooperative.
- Workers stop at safe execution points.
- Repeated cancellation requests are idempotent.
- Cancellation is not considered successful until confirmed.
- Unconfirmed cancellation retains assignment information for later reconciliation.
- A disconnected worker that reconnects with an active assignment should receive the outstanding cancellation request again.
- Completed jobs cannot be cancelled.

If a job is already `SUCCEEDED` or `FAILED`, the Control Plane rejects cancellation.

### 13.5 Concurrent Result Handling

When multiple assignments produce valid results for the same job, the Control Plane accepts the first valid result that successfully performs the atomic terminal transition.

Later results cannot overwrite the terminal job state.

The Control Plane may request cancellation of other active assignments.

If cancellation cannot be confirmed, their assignment records remain available for reconciliation.

## 14. Data Model

The initial implementation will use in-memory storage.

### Job

| Field | Description |
|---|---|
| `ID` | Unique Job ID |
| `TaskType` | Type of computation |
| `Input` | Task input |
| `Status` | Current job state |
| `AttemptCount` | Total execution attempts |
| `Result` | Successful output, if available |
| `Error` | Failure information, if available |
| `CreatedAt` | Creation timestamp |
| `UpdatedAt` | Last update timestamp |

### Worker

| Field | Description |
|---|---|
| `ID` | Persistent Worker ID |
| `Name` | Optional display name |
| `Hostname` | Machine hostname |
| `Endpoint` | Worker HTTP endpoint |
| `CPUCores` | Reported CPU core count |
| `SupportedTasks` | Supported task types |
| `Status` | Availability state |
| `LastHeartbeat` | Most recent heartbeat |

### Assignment

| Field | Description |
|---|---|
| `ID` | Unique Assignment ID |
| `JobID` | Associated Job ID |
| `WorkerID` | Assigned Worker ID |
| `AttemptNumber` | Execution attempt number |
| `Status` | Assignment state |
| `CreatedAt` | Assignment creation time |
| `UpdatedAt` | Last update time |

These models may evolve during implementation.

## 15. Non-Functional Requirements

### Performance

The system should support multiple concurrent jobs and workers without blocking unrelated job operations unnecessarily.

### Reliability

State transitions must be validated. Duplicate events and requests should not corrupt job state.

### Maintainability

Code should be organized into packages with clear responsibilities.

### Portability

The Go applications should be compatible with Windows and Linux.

### Observability

The initial system should provide useful logs for job creation, worker registration, assignment, execution, and failures.

### Security

The initial prototype assumes a trusted local development network. Production deployment requires authentication, authorization, secure transport, and stronger input validation.

## 16. MVP Scope

### v0.1 — Core Working Prototype

- Control Plane executable.
- Worker Agent executable.
- HTTP/JSON communication.
- Job submission and status APIs.
- Worker registration and persistent identity.
- Multiple independent workers.
- Worker-side capacity acceptance and rejection.
- Push-based job dispatch.
- `prime_count` execution.
- Result reporting.
- In-memory storage.
- Basic validation and error handling.
- Graceful shutdown.
- Unit and integration tests.

### v0.2 — Reliability

- Heartbeat-based failure detection.
- Automatic retry and exponential backoff.
- Assignment reconciliation.
- Cooperative cancellation.
- Duplicate assignment handling.
- More extensive failure testing.

### v0.3 — Persistence

- Database-backed job storage.
- Persistent worker and assignment records.
- Control Plane restart recovery.
- Execution history.

### Future Scope

- gRPC transport.
- Docker-based execution isolation.
- Metrics and monitoring.
- Authentication and authorization.
- Resource-aware scheduling.
- Multiple Control Plane replicas.
- Additional task types.

## 17. Development Environment

Initial development will use multiple Go processes on one Windows 11 machine.

| Process | Address |
|---|---|
| Control Plane | `localhost:8080` |
| Worker A | `localhost:8081` |
| Worker B | `localhost:8082` |

Each process runs independently with its own memory space and HTTP endpoint.

Virtual machines are not required for the initial prototype.

Linux and multi-machine testing can be introduced later using WSL2, virtual machines, or separate computers.

## 18. Development Milestones

| Date | Milestone | Expected outcome |
|---|---|---|
| Dec 23 | Project foundation | Module, structure, core models, configuration |
| Dec 24 | Control Plane API | Job submission and status |
| Dec 25 | Worker registration | Persistent identity and registry |
| Dec 26 | Scheduler | Worker selection and dispatch |
| Dec 27 | Task execution | Prime counting and result reporting |
| Dec 28 | Multi-worker integration | Concurrent execution across workers |
| Dec 29 | Reliability basics | Shutdown and error handling |
| Dec 30 | Testing | Unit and integration tests |
| Dec 31 | Project presentation | README, architecture diagram, demo |

## 19. Initial Testing Strategy

### Unit Tests

- Job creation and state transitions.
- Worker registration and re-registration.
- Worker identity persistence.
- Capacity acceptance and rejection.
- Prime-count correctness.
- Retry-delay calculation.
- Input validation.

### Integration Tests

- Submit a job through the Control Plane.
- Register multiple workers.
- Dispatch a job to a worker.
- Execute the task.
- Receive and validate the result.
- Query the final job status.
- Run multiple jobs concurrently.

### Failure Tests

- Worker unavailable during dispatch.
- Worker rejects an assignment.
- Duplicate assignment delivery.
- Duplicate result reporting.
- Concurrent result submissions.
- Control Plane and worker shutdown behavior.

Advanced failure-recovery tests will be expanded in v0.2.

## 20. Design Principles

RelayGrid will follow these principles throughout implementation:

1. The Control Plane is the authoritative source of job state.
2. Jobs and assignments have separate identities.
3. State transitions must be explicit and validated.
4. Concurrent state updates must be safe.
5. Communication failure must be distinguished from execution failure.
6. Workers manage their own local execution capacity.
7. Components should have clear and independent responsibilities.
8. Build the smallest working system before adding advanced infrastructure.

---

**End of RelayGrid Technical Specification v1.0**