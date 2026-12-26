---
layout: app

permalink: /CaptainRecomp/
description: "Captain Toad: Treasure Tracker, recompiled for PC (bring your own game)"

icons:
  - CaptainRecomp/icons/512x512/captaintoadrecomp.png

screenshots:
  - CaptainRecomp/screenshot.png

authors:
  - name: "CitrineEchoes"
    url: "https://github.com/CitrineEchoes"

links:
  - type: GitHub
    url: CitrineEchoes/CaptainRecomp
  - type: Download
    url: https://github.com/CitrineEchoes/CaptainRecomp/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: CaptainRecomp
    Comment: 'Captain Toad: Treasure Tracker, recompiled for PC (bring your own game)'
    Exec: CaptainToadRecomp
    Icon: captaintoadrecomp
    Categories: Game
    Terminal: false
    Actions: Configure
  Desktop Action Configure:
    Name: Captain Toad Configuration
    Exec: CaptainToadRecomp --configure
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
