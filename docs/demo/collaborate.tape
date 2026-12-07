# Issues, the kanban board and a pull request.
Source settings.tape
Output ../images/collaborate.gif

Hide
Type "clear && demo"
Enter
Wait+Screen /Repositories/
Type "/"
Type "api"
Enter
Enter
Wait+Screen /clone/
Show

Sleep 1s
Type "5"
Wait+Screen /Due date is off by one/
Sleep 2s

# the board: move a card to Review
Type "6"
Wait+Screen /In progress/
Sleep 1.5s
Screenshot ../images/board.png
Right
Sleep 600ms
Down
Sleep 600ms
Type "L"
Sleep 1.2s
Left
Sleep 1.5s

# bob's pull request
Type "7"
Wait+Screen /Rate-limit requests per API key/
Sleep 1.2s
Type "/"
Type "rate"
Sleep 500ms
Enter
Enter
Wait+Screen /token bucket/
Sleep 2.5s
Screenshot ../images/pr.png
Tab
Sleep 1.5s
Tab
Sleep 2.5s
Escape
Sleep 1s
