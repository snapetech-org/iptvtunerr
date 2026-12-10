---
category: security
audience: users, operators
area: security
action: none
breaking: false
---
The Plex label proxy now parses XML with defusedxml, rejects oversized payloads, emits allowlisted response headers, and validates stream preview URLs; the related CodeQL alerts are resolved.
