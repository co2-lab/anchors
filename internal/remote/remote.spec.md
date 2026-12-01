<!-- @anchors
  code: RMRNR
  updated_at: 2026-11-30
  layer: infra
-->
# Remote runs — a project's run on another machine the user keeps, its reports brought back

> **Code**: `RMRNR`

## Overview

A project sent its mutation runs and suites to other machines by hand — a git bundle of HEAD,
the run there, the reports copied back with the machine's paths rewritten by hand —, and it went
wrong more than once. The machines are the user's (`~/.anchors/machines.yaml`, or
`$ANCHORS_MACHINES`), never the project's: reached over SSH by key, prepared by the user once;
Anchors provisions nothing.

```yaml
machines:
  - name: ec2-mutation
    ssh: ubuntu@203.0.113.10      # any ssh destination; an alias of ~/.ssh/config works
    path: ~/work/{project}        # the auxiliary workspace
    role: mutation                # agent | tests | mutation
    session: ec2-1                # the ANCHORS_SESSION its runs take
```

A run refuses a machine with another Anchors version and a workspace with changes of its own,
sends a bundle of HEAD and checks it out there detached under `refs/leader/<branch>`, runs the
command detached — a dropped connection does not end it —, follows its output until it ends, and
brings back each declared report the run changed, with the machine's paths rewritten to the
leader's.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a machine | name, ssh destination and path, each once | a field missing, a name twice, an unknown field | this unit: refuses the file (`RMRNR-E02`) |
| the machine | a Unix host with ssh by key, git, `anchors` on its PATH at the leader's version | another version, a workspace with changes | this unit: refuses the run (`RMRNR-E01`) |
| the reports | the paths the project's suites declare | — | the configuration |

## Effects

| Effect | Description |
| --- | --- |
| `RMRNR-B01` | A run sends HEAD to the machine's workspace, runs the command there detached with the machine's session, follows its output until it ends, returns its exit code, and brings back each report whose content the run changed, the machine's workspace path rewritten to the leader's root, with the commit sent. (`Run`) |
| `RMRNR-B02` | The user's machines are read from their file — none when it does not exist —, a machine is found by name, and a workspace's `{project}` is the project's folder name. (`Load`, `Find`, `Machine.Workspace`, `File`) |
| `RMRNR-B03` | What the run printed between the last read of its output and its end is printed once the end is seen: a run that ends between two reads loses none of its output. (`Run`) |
| `RMRNR-B04` | In git mode the run's commits beyond what was sent and what it left uncommitted are said, in the `Arrival`; with `Bring` its commits come back as a bundle fetched under `refs/remotes/<machine>/<id>` — nothing is merged into the leader's branch. (`arriveGit`) |
| `RMRNR-B05` | In files mode (`Mode: files`) the workspace is a plain copy confronted with the leader's tracked files by hash: a difference refuses the run, naming the files, unless `Sync` sends the leader's version of each; the tracked files the run changed are said, and those `BringOut` names are copied under `.anchors/remote/<id>/files/` — the leader's tree is left as it was. (`departFiles`, `arriveFiles`) |
| `RMRNR-B06` | A connection dropped while the run goes on is said and tried again; once reached the run is followed to its end, and past the limit it is left to go on there, its output's folder named. (`follow`) |
| `RMRNR-B07` | `Choose` places a run on the machine of a role with the most CPUs free, as its own load queue says (`anchors load --json`, read by `Free` into a `MachineLoad`); an unreachable machine is left out and said, and no reachable machine of the role is refused. |
| `RMRNR-B08` | The script travels to the machine as base64 decoded and run by `sh` — through WSL on a machine whose `Shell` is `wsl` —, and files travel through the same connection, so no shell between, a login shell or Windows', reads it. (`SSH.Exec`, `For`, `remoteCommand`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `RMRNR-E01` | The machine's Anchors is another version, or its workspace has changes of its own. | The run is refused before anything runs, naming the version or the files. | Another version writes the map another way; a dirty workspace would be measured with the run. |
| `RMRNR-E02` | A machine has no name, ssh destination or path, a name is declared twice, a field is unknown, or its shell or mode is not one Anchors knows. | The file does not load, naming the problem. | A machine nobody can reach, or two of one name, would send a run to the wrong place. |
