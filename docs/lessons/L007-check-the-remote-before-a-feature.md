# L007 — Two machines designed one feature

Date: 2027-01-02 · Area: process · Source: user · Status: active
Keywords: start-feature, branch, remote, fetch, worktree, duplicate, parallel, design

## Symptom

One session designed, planned, and reviewed a module for work locations. The remote already had `feature/work-location` for the same topic.

## Cause

The session read `dev` and the local branches only. Another machine of the owner had pushed the branch in between.

## Rule

Before you start a feature, run git fetch and list the remote branches and worktrees for its topic.

## Guard

None yet. Proposed: a line in step 1 of `start-feature`. It waits for a change of the skills.

## Evidence

The owner pointed to the branch on 2027-01-02, after the plan of the duplicate was finished.
