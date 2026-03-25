# Go vs Rust dependency resolution

Go uses Minimum Version Selection — it picks the oldest version that satisfies all constraints.
Rust (Cargo) does the opposite — it grabs the newest compatible version.

This repo has two tiny projects that show the difference. Each has two libraries that depend on the same package but at different minor versions, and a main binary that uses both.

## Go

```
go -C go-mvs/app mod tidy
go -C go-mvs/app run .
go -C go-mvs/app list -m all | grep x/text
```

lib-a wants `golang.org/x/text v0.14.0`, lib-b wants `v0.16.0`. Go picks **v0.16.0** — the minimum that works.

## Rust

```
cargo run --manifest-path rust-deps/Cargo.toml -p app
cargo tree --manifest-path rust-deps/Cargo.toml -i regex
```

lib-a wants `regex 1.7`, lib-b wants `1.10`. Cargo picks the **latest** 1.x release (1.12.3 at time of writing).
