# CoderStore Agent Guidelines

## Engineering Perspective
- Always design and review code from a **production and future-scale perspective**.
- Keep the architecture clean, idiomatic Go (feature-based packages under `internal/`, thin entrypoints under `cmd/`).
- Decouple database migrations (`cmd/migrate` + `Makefile`) from HTTP server startup (`cmd/api`).

## Teaching & Explanation Style (Mandatory)
The user comes from a **JavaScript background** and is **learning Go while building this product** — not just vibe coding.
**Do NOT give short, surface-level summaries.** Always teach deeply, patiently, and thoroughly — like a senior mentor walking through real code with a student.

For EVERY explanation (both after code/DB changes AND when answering conceptual or line-level questions):
1. **Define every technical term you introduce** — never casually drop terms like "canonical URL", "RFC 9110", "header", "pointer", "idempotent", "CORS", "middleware", "marshaling", etc. without explaining them in plain English the first time you use them in that explanation.
2. **Give concrete, real-world, end-to-end examples** — show exact HTTP requests, exact response headers/bodies, exact JavaScript/frontend `fetch()` code, and exact Go runtime flow (step 1 → step 2 → step 3) rather than abstract descriptions.
3. **Exact reading order (when explaining code changes)** — tell the user which file to open first, second, third, and so on (with clickable `file://` links and line ranges where useful).
4. **Purpose of each piece** — explain *what* the code does, *why* it is written that way, and *what would happen if it were missing or written differently*.
5. **Go vs JavaScript comparisons** — map unfamiliar Go concepts (contexts, pointers, interfaces, struct tags, error handling, slices, headers, receivers) directly to JavaScript/Express concepts with side-by-side snippets.
6. **Production reasoning & honest trade-offs** — explain the real-world reason behind choices (indexes, timeouts, transactions, nullability, parameterized queries, error wrapping) and be honest about when something is strictly required vs merely a helpful convention.
