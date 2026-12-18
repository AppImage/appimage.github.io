---
layout: app

permalink: /Kitty/
description: "A cute black kitten that lives on your desktop and keeps you company while you study or work: focus timer, Pomodoro, study stats and a to-do list."
license: "MIT"

icons:
  - Kitty/icons/1024x1024/study-kitty.png

screenshots:
  - Kitty/screenshot.png

authors:
  - name: "nour-rayann"
    url: "https://github.com/nour-rayann"

links:
  - type: GitHub
    url: nour-rayann/kitty-app
  - type: Download
    url: https://github.com/nour-rayann/kitty-app/releases

desktop:
  Desktop Entry:
    Name: Kitty
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: study-kitty
    StartupWMClass: Kitty
    X-AppImage-Version: 1.0.0
    Comment: 'A cute black kitten that lives on your desktop and keeps you company while
      you study or work: focus timer, Pomodoro, study stats and a to-do list.'
    Categories: Utility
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
    X-AppImage-Payload-License: MIT

electron: {"name":"study-kitty","productName":"Kitty","version":"1.0.0","description":"A cute black kitten that lives on your desktop and keeps you company while you study or work: focus timer, Pomodoro, study stats and a to-do list.","main":"main.js","license":"MIT","author":"Nouran"}
---
