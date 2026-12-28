---
layout: app

permalink: /CraftedWorldRecomp/
description: "Yoshi's Crafted World, recompiled for PC (bring your own game)"

icons:
  - CraftedWorldRecomp/icons/512x512/craftedworldrecomp.png

screenshots:
  - CraftedWorldRecomp/screenshot.png

authors:
  - name: "CitrineEchoes"
    url: "https://github.com/CitrineEchoes"

links:
  - type: GitHub
    url: CitrineEchoes/CraftedWorldRecomp
  - type: Download
    url: https://github.com/CitrineEchoes/CraftedWorldRecomp/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: CraftedWorldRecomp
    Comment: Yoshi's Crafted World, recompiled for PC (bring your own game)
    Exec: CraftedWorldRecomp
    Icon: craftedworldrecomp
    Categories: Game
    Terminal: false
    Actions: Configure
  Desktop Action Configure:
    Name: CraftedWorldRecomp Configuration
    Exec: CraftedWorldRecomp --configure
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
    X-AppImage-Glibc-Required: GLIBC_2.35
---
