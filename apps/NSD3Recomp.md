---
layout: app

permalink: /NSD3Recomp/
description: "Diablo III, built on your PC from your own PS4 copy"
license: "GPL-3.0"

icons:
  - NSD3Recomp/icons/256x256/nsd3recomp.png

screenshots:
  - NSD3Recomp/screenshot.png

authors:
  - name: "loremipsum1077"
    url: "https://github.com/loremipsum1077"

links:
  - type: GitHub
    url: loremipsum1077/NSD3Recomp
  - type: Download
    url: https://github.com/loremipsum1077/NSD3Recomp/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: NSD3Recomp
    Comment: Diablo III, built on your PC from your own PS4 copy
    Exec: AppRun
    Icon: nsd3recomp
    Categories: Game
    Terminal: false
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|loremipsum1077|NSD3Recomp|latest|NSD3Recomp-*-update.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: GPL-3.0
---
