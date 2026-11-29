---
name: Problem report
about: envset changed a file wrongly, refused something it should allow, or failed
title: ""
labels: bug
---

<!-- This page is public. Remove secrets, tokens and anything private before posting.
     Never attach your startup files or envset's backups. -->

**The command you ran**

**What you expected**

**What happened** (the output, with values removed)

**Your setup**
- `envset version`:
- `sw_vers -productVersion`:
- `uname -m`:
- Shell (`envset detect`, the "Placing for" line):

**Log** — the lines for that run from `~/.config/envset/logs/envset.log`
(add `-v` to the command for more detail). The log is designed to leave out
values, but it shows variable names and file paths, which include your user name.
