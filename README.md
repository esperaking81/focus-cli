# focus-cli

A frictionless daily focus system for developers juggling multiple projects.

Built with Go — one binary, zero dependencies, persistent JSON storage, and a SwiftBar menu bar integration.

---

## The Problem

Switching between multiple projects creates cognitive overload. Every unfinished context running in the background drains energy before you even write a line of code.

**focus-cli** solves this with a simple rule: one project per day, decided the night before. No choices in the morning.

---

## How It Works

- **Sunday** — map your projects to days of the week with `focus week`
- **Every evening** — close the day with `focus done`, define the next task before you stop
- **Every morning** — open your terminal, your focus is already there

The menu bar displays your current focus at all times: `🎯 project → task`

---

## Installation

### Prerequisites

- Go 1.21+
- [SwiftBar](https://swiftbar.app) (for menu bar integration, macOS only)

### Build from source

```bash
git clone https://github.com/esperaking81/focus-cli.git
cd focus-cli
go build -o focus .
mv focus /usr/local/bin/focus
```

---

## Commands

### Project Management

```bash
# Add a new project
focus project add "My App"

# List all projects with their status and next task
focus project list

# Define the next task for a project
focus project next <slug> "Task description"

# Pause a project (removes from weekly rotation)
focus project pause <slug>

# Archive a completed or abandoned project
focus project archive <slug>
```

### Daily Workflow

```bash
# Sunday setup — map projects to days of the week
focus week

# See your focus for today
focus today

# End of day — mark task as done or skipped, define next task
focus done

# Review your week — see what you shipped
focus review
```

---

## Menu Bar (SwiftBar)

Create a plugin file:

```bash
mkdir -p ~/Developer/swiftbar-plugins
touch ~/Developer/swiftbar-plugins/focus.1m.sh
chmod +x ~/Developer/swiftbar-plugins/focus.1m.sh
```

Add this content:

```bash
#!/bin/bash
export PATH="/usr/local/bin:$PATH"
focus today
```

SwiftBar will refresh every minute and display your current focus in the menu bar.

---

## Data

All data is stored in `~/.focus/db.json` — a single plain JSON file. No database, no cloud, no account.

```json
{
  "projects": {
    "my-app": {
      "name": "My App",
      "slug": "my-app",
      "nextTask": "Implement auth",
      "status": "active"
    }
  },
  "week": {
    "Monday": "my-app",
    "Tuesday": "my-app"
  },
  "history": [
    {
      "projectId": "my-app",
      "task": "Setup project structure",
      "date": "2026-03-02",
      "status": "done"
    }
  ]
}
```

---

## Stack

- **Go** — compiled to a single native binary
- **[Cobra](https://github.com/spf13/cobra)** — CLI framework
- **[promptui](https://github.com/manifoldco/promptui)** — interactive prompts
- **[go-pretty](https://github.com/jedib0t/go-pretty)** — table rendering
- **SwiftBar** — menu bar integration

---

## Roadmap

- [ ] `focus review --week` — filter history by current week
- [ ] `focus reset` — clear weekly mapping
- [ ] Web UI dashboard
- [ ] `focus review --project <slug>` — per-project history

---

## Philosophy

> Reduce friction. Make the next step obvious. Accept imperfection. Define clear endings.

Most productivity systems fail because they require willpower to maintain. focus-cli is designed to work even when you don't feel like it — the system makes the decision, not you.
