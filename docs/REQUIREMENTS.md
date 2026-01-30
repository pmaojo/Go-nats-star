# Project Requirements

| ID | Title | Priority | Status |
|---|---|---|---|
| REQ-1 | Stack: Go + NATS JetStream (File Store) | Medium | Pending |
| REQ-2 | Inbound: HTTP Ingress, validate X-Hub-Signature, publish to whatsapp.inbound | Medium | Pending |
| REQ-3 | Inbound Worker: Subscribe whatsapp.inbound, parse JSON, execute logic, ACK manually | Medium | Pending |
| REQ-4 | Outbound Dispatcher: POST /send, try direct HTTP (wapikit), if transient error -> publish to whatsapp.outbound.retry | Medium | Pending |
| REQ-5 | Outbound Recovery Worker: Subscribe whatsapp.outbound.retry, exponential backoff, retry HTTP, ACK/NACK | Medium | Pending |

## Details

### REQ-1: Stack: Go + NATS JetStream (File Store)
- **Priority:** Medium
- **Status:** Pending
- **Created:** 2026-01-30T01:28:02Z

### REQ-2: Inbound: HTTP Ingress, validate X-Hub-Signature, publish to whatsapp.inbound
- **Priority:** Medium
- **Status:** Pending
- **Created:** 2026-01-30T01:28:02Z

### REQ-3: Inbound Worker: Subscribe whatsapp.inbound, parse JSON, execute logic, ACK manually
- **Priority:** Medium
- **Status:** Pending
- **Created:** 2026-01-30T01:28:02Z

### REQ-4: Outbound Dispatcher: POST /send, try direct HTTP (wapikit), if transient error -> publish to whatsapp.outbound.retry
- **Priority:** Medium
- **Status:** Pending
- **Created:** 2026-01-30T01:28:02Z

### REQ-5: Outbound Recovery Worker: Subscribe whatsapp.outbound.retry, exponential backoff, retry HTTP, ACK/NACK
- **Priority:** Medium
- **Status:** Pending
- **Created:** 2026-01-30T01:28:02Z
