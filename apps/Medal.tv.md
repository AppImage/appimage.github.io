---
layout: app

permalink: /Medal.tv/
description: "Sets up the Medal desktop app on Linux, then starts it (unofficial)"
license: "GPL-3.0"

icons:
  - Medal.tv/icons/256x256/medaltv-linux.png

screenshots:
  - Medal.tv/screenshot.png

authors:
  - name: "Dave-Swagten"
    url: "https://github.com/Dave-Swagten"

links:
  - type: GitHub
    url: Dave-Swagten/Medaltv-Linux
  - type: Download
    url: https://github.com/Dave-Swagten/Medaltv-Linux/releases

desktop:
  Desktop Entry:
    Name: Medaltv-Linux
    Comment: Sets up the Medal desktop app on Linux, then starts it (unofficial)
    Exec: AppRun %U
    Icon: medaltv-linux
    Type: Application
    Categories: Game
    Terminal: false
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
    X-AppImage-Glibc-Required: GLIBC_2.17
    X-AppImage-Payload-License: GPL-3.0
---
