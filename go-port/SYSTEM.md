# Go port: the list, the work, the mark

1. **The list** is `go-port/todo.md`. Each cause has a number, a goal, a measure that prints the number, and a proof that passes when the cause is closed. The line `subject: <cause>` names the one in work.
2. **Do the work.** Fix the code of the subject in the checkout. Check it: `python3 go-port/factory/f.py check <cause> <package folders>`.
3. **Mark it off.** `python3 go-port/factory/f.py land <cause>` runs one full `bun check` and makes one commit when it passes. `python3 go-port/factory/f.py prove <cause>` runs the proof. A cause is off the list when its proof passes in the checkout after a landing. Then take the next cause.

Where we are: `bun factory` shows the page `go-port/factory/report.html`, and `python3 go-port/factory/f.py status` prints the same.
