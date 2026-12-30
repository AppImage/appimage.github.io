---
layout: app

permalink: /CINES/
description: "Play offline against a friend or the computer, solve puzzles and review games"
license: "Apache-2.0"

icons:
  - CINES/icons/256x256/io.github.sanketsudake.cines.png
screenshots:
- https://raw.githubusercontent.com/sanketsudake/CINES/master/screenshot/desktop.png

authors:
  - name: "sanketsudake"
    url: "https://github.com/sanketsudake"

links:
  - type: GitHub
    url: sanketsudake/CINES
  - type: Download
    url: https://github.com/sanketsudake/CINES/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: CINES
    GenericName: Chess
    Comment: Play offline against a friend or the computer, solve puzzles and review
      games
    Exec: cines
    Icon: io.github.sanketsudake.cines
    Terminal: false
    Categories: Game
    Keywords: chess
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: Apache-2.0
---
