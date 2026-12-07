# Demo-GIF aufnehmen: vhs docs/demo.tape (braucht vhs und laufendes Docker)
Output docs/demo.gif
Set FontSize 18
Set Width 1100
Set Height 600
Set TypingSpeed 60ms

Hide
Type `export PATH="$PWD/bin:$PATH" && rm -rf ~/adocslides-demo && mkdir ~/adocslides-demo && cd ~/adocslides-demo && clear` Enter
Show

Type "adocslides init" Enter
Sleep 1.5s
Type 'adocslides new "My First Talk"' Enter
Sleep 1.5s
Type "adocslides build" Enter
Sleep 8s
Type "ls dist" Enter
Sleep 3s
