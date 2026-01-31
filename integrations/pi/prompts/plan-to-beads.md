---
description: Convert a plan file into a beads epic with tasks and dependencies.
---
# Convert Plan to Beads Tasks

Convert a plan file into beads issues for cross-session tracking.

## Arguments
$ARGUMENTS (optional - path to plan file; defaults to plan.md or latest .pi/plans/*.md)

---

## Agent Instructions

1. **Find the plan file**
   - If argument provided, use that path
   - Otherwise, try:
     - `plan.md` in the repo root
     - `ls -t .pi/plans/*.md 2>/dev/null | head -1`
   - If no file is found, ask the user for the path

2. **Read and parse the plan structure**
   - Title: first `# Plan:` or `#` heading
   - Summary: section under `## Summary` (or `## Overview`)
   - Tasks: each `### Phase N:` or `### N.` section
   - File list: include in epic description if the plan has an explicit file list

3. **Create the epic**
   ```bash
   bd create "[Plan Title]" -t epic -p 1 -d "[summary]. Files: N to modify." --json
   ```

4. **Create tasks from phases**
   - Each phase becomes a task
   - Use the first paragraph of the phase as the description
   ```bash
   bd create "[Phase title]" -t task -p 2 -d "[description]" --json
   ```

5. **Add sequential dependencies**
   - Phases are sequential: `bd dep add <phase2> <phase1>`

6. **Link tasks to the epic**
   - `bd dep add <epic> <task>` for each task

7. **Return a concise summary** (not raw output):
   ```
   Created from: [filename]

   Epic: [title] ([epic-id])
     ├── [Phase 1] ([id]) - ready
     ├── [Phase 2] ([id]) - blocked by [prev]
     └── [Phase 3] ([id]) - blocked by [prev]

   Total: [N] tasks
   Run `bd ready` to start.
   ```

## Notes

- Original plan file is preserved for reference
- Task descriptions use the first paragraph only (keeps them scannable)
- Sequential phases get automatic dependencies
