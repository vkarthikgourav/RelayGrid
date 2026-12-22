## Worker Registration and Identity

- Worker IDs are automatically generated during first startup.
- IDs are presisted locally.
- Workers reuse their existing IDs after restarting.
- Each worker maintains its own identiy storage.
- A worker must not silently change its identity during normal operation.
