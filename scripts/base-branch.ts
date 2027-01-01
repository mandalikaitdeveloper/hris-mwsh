/** The ref a branch is compared with: `origin/dev` when a remote has it, else the local `dev`. */
export function baseRef(cwd: string): string {
  const run = Bun.spawnSync(["git", "show-ref", "--verify", "--quiet", "refs/remotes/origin/dev"], { cwd });
  return run.exitCode === 0 ? "origin/dev" : "dev";
}
