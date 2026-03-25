# Net-Cat

A **simplified netcat clone** in Go for TCP chat with multiple clients.

---

## Features

* TCP server supporting multiple client connections (1 to many).
* Maximum **10 concurrent clients**.
* Clients must choose a **name** before joining.
* New clients receive chat history when joining.
* Server broadcast events for join/leave and messages.
* Messages include **timestamp** and **username**.
* Default port is `8989` if unset.
* Graceful client/server error handling and input validation.
* Empty messages are ignored.
* Rename with `/name newName` command.
* Emojis and unprintable characters are not supported.

---

## Usage

### Build

```bash
go build -o TCPChat .
```

### Run server

```bash
./TCPChat 8989
```

### Connect as client

```bash
nc localhost 8989
```

---

## Project Structure

```
net-cat/
├─ go.mod
├─ main.go
├─ server/          # Server-side implementation (if exists)
├─ client/          # Client-side helpers (if exists)
├─ TCPChat          # build output (artifact)
```

