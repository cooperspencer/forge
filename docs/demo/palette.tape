# The command palette: ctrl+k, a few letters, enter.
Source settings.tape
Output ../images/palette.gif

Hide
Type "clear && demo"
Enter
Wait+Screen /Repositories/
Show

Sleep 1.2s
Ctrl+K
Sleep 1s
Type@120ms "api"
Sleep 1.2s
Enter
Wait+Screen /clone/
Sleep 1.5s

Ctrl+K
Sleep 800ms
Type@120ms "boa"
Sleep 1.5s
Screenshot ../images/palette.png
Enter
Wait+Screen /In progress/
Sleep 2s

Ctrl+K
Sleep 800ms
Type@120ms "nwis"
Sleep 2s
Escape
Sleep 1s
