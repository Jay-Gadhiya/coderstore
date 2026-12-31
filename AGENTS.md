# CoderStore Agent Guidelines

## Engineering Perspective
- Always design and review code from a **production and future-scale perspective**.
- Keep the architecture clean, idiomatic Go (feature-based packages under `internal/`, thin entrypoints under `cmd/`).
- Decouple database migrations (`cmd/migrate` + `Makefile`) from HTTP server startup (`cmd/api`).

## Teaching & Explanation Style (Mandatory)
The user comes from a **JavaScript background** and is **learning Go while building this product** — not just vibe coding.

After making code or database changes, ALWAYS explain clearly and step by step:
1. **Exact reading order** — tell the user which file to open first, second, third, and so on (with clickable `file://` links and line ranges where useful).
2. **Purpose of each piece** — explain *what* the code does and *why* it is written that way (not just a high-level summary).
3. **Go vs JavaScript comparisons** — briefly map unfamiliar Go concepts (contexts, pointers, interfaces, struct tags, error handling, slices, etc.) to JavaScript/Express concepts when helpful.
4. **Production reasoning** — point out the real-world reason behind choices (indexes, timeouts, transactions, nullability, parameterized queries, error wrapping).
