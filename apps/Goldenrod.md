---
layout: app

permalink: /Goldenrod/
description: "The screenwriting studio for filmmakers. Write, outline, revise and prep industry-format screenplays. Local-first, free and open source."
license: "Apache-2.0"

icons:
  - Goldenrod/icons/1024x1024/goldenrod.png

screenshots:
  - Goldenrod/screenshot.png

authors:
  - name: "wassermanproductions"
    url: "https://github.com/wassermanproductions"

links:
  - type: GitHub
    url: wassermanproductions/goldenrod
  - type: Download
    url: https://github.com/wassermanproductions/goldenrod/releases

desktop:
  Desktop Entry:
    Name: Goldenrod
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: goldenrod
    StartupWMClass: Goldenrod
    X-AppImage-Version: 1.0.0
    Comment: The screenwriting studio for filmmakers. Write, outline, revise and prep
      industry-format screenplays. Local-first, free and open source.
    MimeType: application/x-goldenrod
    Categories: Office
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: dynamic
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"goldenrod","productName":"Goldenrod","version":"1.0.0","description":"The screenwriting studio for filmmakers. Write, outline, revise and prep industry-format screenplays. Local-first, free and open source.","main":"out/main/index.js","type":"module","author":"Sam Wasserman","homepage":"https://wassermanproductions.com","repository":"github:wassermanproductions/goldenrod","license":"Apache-2.0"}
---
