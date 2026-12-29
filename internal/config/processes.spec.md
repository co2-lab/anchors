<!-- @anchors
  code: PRCSS
  updated_at: 2026-12-29
  layer: config
-->
# Processes — the processes the project starts and may forget, and the machine's limits

> **Code**: `PRCSS`

## Overview

A project starts processes that outlive their purpose: a test runner's workers, a dev server, a
watcher. The project names each by a pattern of its command line, with the limits past which it is
stuck or runaway — how long it may live, the memory and the CPUs it may hold, each a Limit (LMTSI)
that may depend on the machine —, and whether Anchors closes it once past (`clear: auto`, the
default) or only says so (`clear: never`). The machine's own limits — free memory, load — only warn.

```yaml
processes:
  watch:
    - name: test workers
      pattern: '^\S*node( -\S+)* \S*/jest-worker/'
      max_age: 2h
      max_memory: 25%
      max_cpu:
        - when: {cpus: "<=2"}
          value: 1
        - value: 4
      sustained: 5m
  machine:
    warn_free_memory: 10%
    warn_load: 100%
```

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| `watch[].name` | a name, once | empty, or declared twice | this unit (`PRCSS-E01`) |
| `watch[].pattern` | a regular expression | empty, or one that does not compile | this unit (`PRCSS-E01`) |
| the limits | at least one of `max_age`, `max_memory`, `max_cpu` | none | this unit (`PRCSS-E01`) |
| `max_age`, `sustained` | `Nd` or a duration | anything else | this unit (`PRCSS-E01`) |
| `max_memory`, `max_cpu`, `machine.*` | a Limit of bytes or of a count | one that does not read | Limit (`LMTSI-E01`) |
| `watch[].clear` | `auto`, `never`, or empty (auto) | anything else | this unit (`PRCSS-E01`) |

## Effects

| Effect | Description |
| --- | --- |
| `PRCSS-B01` | The project names each kind of process by a pattern, with its limits, the window it must stay over a memory or CPU limit before it counts (5 minutes by default), and the machine's limits. (`Processes`, `ProcessWatch`, `MachineLimits`, `SustainedFor`, `MaxAgeFor`, `Regexp`) |
| `PRCSS-B02` | A process past a limit is closed by default; `clear: never` only says it. (`AutoClose`) |
| `PRCSS-B03` | A pattern is anchored when every way it matches starts at the beginning of the command line. (`Anchored`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `PRCSS-E01` | A kind with no name or one twice, no pattern or one that does not compile, no limit at all, a window that does not read, or a clear that is neither auto nor never. | The configuration does not load, naming the field. | A pattern that does not compile watches nothing; a kind with no limit is never past one; a clear misspelled must not be read as the default, which closes. |
