# CI: the runs of a repository and a failing job's log.
Source settings.tape
Output ../images/pipelines.gif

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
Type "9"
Wait+Screen /pull_request|pull request/
Sleep 2s
Screenshot ../images/pipelines.png
Enter
Wait+Screen /test/
Sleep 2s
# the failed job: its log shows on the right
Down
Wait+Screen /FAIL/
Sleep 3s
Screenshot ../images/run.png
Escape
Sleep 1s
