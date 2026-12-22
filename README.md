# RelayGrid

RelayGrid is a lightweight, self-hosted distributed batch workload orchestration system designed for small engineering teams.

It allows a centralized Control Plane to accept computational jobs, schedule them across multiple workers, and track their execution and results.

## Project Status

Under active development.

## Initial Goals

- Submit computational jobs through an HTTP API.
- Register and manage multiple workers.
- Schedule and dispatch jobs to available workers.
- Execute distributed batch workloads.
- Track job lifecycle and execution results.

## Technology

- **Language:** Go
- **Communication:** HTTP
- **Initial Storage:** In-memory
- **Architecture:** Control Plane + Worker Agents

## Vision

Build a practical distributed systems project while exploring concurrency, networking, scheduling, fault tolerance, and distributed job execution.