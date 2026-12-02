# Newline and escape analysis

First-turn decoded file content classification (16 tasks):

- A: 1 actual-newline / 14 literal-backslash-n; D: 0/15; E: 15/0; F: 15/0.
- The direct transformation alone reproduces the newline effect.
- No global escape repair was applied.

Escape-control partition: both D and E 0/16; this is a floor effect and does not show preservation or harm. General subset: both 0/16. These results do not establish escape safety or general non-inferiority.
