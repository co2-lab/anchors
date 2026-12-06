<!-- @anchors
  code: BFEBR
  updated_at: 2026-12-06
  layer: spec
-->
# BranchFlowEnforced — the doctor says when a declared branch flow is run by no CI

> **Code**: `BFEBR`

## Overview

The branch flow — which branch takes which, and what each must carry back (`propagate`) — is
confronted in three places: the pull request and the push in the CI (`anchors branch check`),
and the pre-push hook. The hook is the author's own, and `--no-verify` skips it. A flow that
no CI file runs is confronted only there, and nothing says so: the work merges as if the flow
allowed it.

The doctor reads the project's CI definitions — GitHub's workflows and the single files of
the other common CIs — and warns when a branch flow is declared and none runs
`anchors branch check`, saying where to run it.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the flow | the configuration's `branch_flow` | none declared | this unit: no finding |
| the CI | `.github/workflows/*.yml` and `*.yaml`, `.gitlab-ci.yml`, `.circleci/config.yml`, `bitbucket-pipelines.yml`, `azure-pipelines.yml`, `Jenkinsfile` | another CI's file | this unit: it is not read |

## Effects

| Effect | Description |
| --- | --- |
| `BFEBR-B01` | A declared branch flow that no CI file runs (`anchors branch check` in none of them) is a warning `branch-flow-unenforced`, saying the hook alone is skipped by `--no-verify` and to run the check on every pull request and push. (`checkBranchFlowEnforced`) |
| `BFEBR-B02` | A CI file running `anchors branch check`, in any of the CIs read, or no branch flow declared, leaves no finding. (`ciFiles`) |

## Errors

none — a CI file that cannot be read runs nothing.
