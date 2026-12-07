@AGENTS.md

## Claude-specific notes

- `AGENTS.md` (imported above) is the shared instruction file for every coding
  agent. Put anything that applies to all agents there, not here.
- Use this file only for behaviour specific to Claude Code.
- When delivering a change, produce the patch with `git format-patch` and do not
  run `git commit` on the maintainer's branch or `git push`.
