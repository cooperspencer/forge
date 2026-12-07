# A tour: the repository list, code with a rendered README, a file, a diff.
Source settings.tape
Output ../images/tour.gif

Hide
Type "clear && demo"
Enter
Wait+Screen /Repositories/
Show

Sleep 1.5s
Screenshot ../images/home.png
Down
Sleep 400ms
Down
Sleep 600ms

# open acme/api by filtering the list
Type "/"
Sleep 300ms
Type "api"
Sleep 500ms
Enter
Enter
Wait+Screen /clone/
Sleep 2.5s
Screenshot ../images/repo.png

# a file, with syntax highlighting
Type "/"
Type "internal"
Enter
Enter
Sleep 800ms
Type "/"
Type "invoice"
Enter
Enter
Sleep 800ms
Type "/"
Type "invoice.go"
Sleep 400ms
Enter
Enter
Wait+Screen /package invoice/
Sleep 2.5s
Screenshot ../images/file.png
Down@80ms 12
Sleep 1s
Escape
Sleep 800ms

# commits and a diff
Type "2"
Wait+Screen /httpapi: list invoices/
Sleep 1.5s
Enter
Wait+Screen /@@/
Sleep 2.5s
Screenshot ../images/diff.png
Escape
Sleep 1s
