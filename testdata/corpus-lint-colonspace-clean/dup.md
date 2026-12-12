---
type: Note
title: Sequence-item block scalar
steps:
  - |
    Note: this is: literal text, not a mapping entry.
---

# Sequence-item block scalar

Binder parses this file cleanly and `binder validate` calls it conformant.
The `Note:` line is the literal interior of a sequence-item block scalar.
Nothing here is a colon-space defect, so the advisory must stay silent — see
[tagged](tagged.md).
