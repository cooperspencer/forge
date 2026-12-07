# Themes: T opens the picker, moving previews each theme on everything.
Source settings.tape
Output ../images/themes.gif

Hide
Type "clear && demo"
Enter
Wait+Screen /Repositories/
Type "/"
Type "api"
Enter
Enter
Wait+Screen /clone/
Type "T"
Wait+Screen /Move to preview/
Show

Sleep 1.5s
Down
Sleep 1.4s
Down
Sleep 1.4s
Down
Sleep 1.4s
Down
Sleep 1.4s
Down
Sleep 1.4s
Screenshot ../images/theme-nord.png
Down
Sleep 1.4s
Down
Sleep 1.4s
Down
Sleep 1.4s
Down
Sleep 1.4s
Down@600ms 5
Sleep 1s
Down
Sleep 1.4s
Down
Sleep 1.4s
Down
Sleep 1.4s
Down
Sleep 1.4s
Type "/"
Type@120ms "mocha"
Enter
Sleep 1s
Enter
Wait+Screen /theme: catppuccin-mocha/
Sleep 2.5s
Screenshot ../images/theme-mocha.png
