# Pi Integration for Beads

Integration for [pi coding agent](https://github.com/badlogic/pi-mono) with beads issue tracking.

## Prerequisites

```bash
# Install beads
curl -fsSL https://raw.githubusercontent.com/steveyegge/beads/main/scripts/install.sh | bash

# Initialize beads in your project
bd init
```

## Installation

```bash
bd setup pi
```

This adds the beads workflow section to `AGENTS.md`, which pi loads on startup.
If pi is already running, use `/reload` or restart pi to pick up the new instructions.

### Optional: /plan-to-beads Prompt Template

Copy the prompt template so `/plan-to-beads` is available in pi:

```bash
# Global
cp prompts/plan-to-beads.md ~/.pi/agent/prompts/

# Or project-local
cp prompts/plan-to-beads.md .pi/prompts/
```

## /plan-to-beads

Converts a plan file into a beads epic with tasks and dependencies.

```
/plan-to-beads                    # Uses plan.md or most recent .pi/plans/*.md
/plan-to-beads path/to/plan.md    # Convert a specific plan
```

**What it does:**
- Parses plan structure (title, summary, phases)
- Creates an epic for the plan
- Creates tasks from each phase
- Sets up sequential dependencies

## Verification

```bash
bd setup pi --check
```

## Removal

```bash
bd setup pi --remove
```

## Related

- `bd prime` - Full workflow context (manual, when needed)
- `bd ready` - Find unblocked work

## License

Same as beads (see repository root).
