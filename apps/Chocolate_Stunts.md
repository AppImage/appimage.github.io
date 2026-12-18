---
layout: app

permalink: /Chocolate_Stunts/
description: "Play and build tracks in the classic Stunts racing game"

icons:
  - Chocolate_Stunts/icons/scalable/restunts.svg
screenshots:
- https://raw.githubusercontent.com/CommonLoon102/restunts-bb11/main/screenshot.png

authors:
  - name: "CommonLoon102"
    url: "https://github.com/CommonLoon102"

links:
  - type: GitHub
    url: CommonLoon102/restunts-bb11
  - type: Download
    url: https://github.com/CommonLoon102/restunts-bb11/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Chocolate Stunts
    Comment: Choose game options and play Stunts with your original data
    Exec: restunts-launcher
    Icon: restunts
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
    X-AppImage-Glibc-Required: GLIBC_2.9

appdata:
  Type: desktop-application
  ID: io.github.commonloon102.chocolatestunts
  Name:
    C: Chocolate Stunts
  Summary:
    C: Play and build tracks in the classic Stunts racing game
  Description:
    C: >-
      <p>Chocolate Stunts is a modern port of Stunts 1.1, the 1991 racing game.
            Drive custom cars, build stunt tracks and race against replays.
            Optional enhancements include widescreen graphics, a higher frame rate
            and an extended track editor.</p>
      <p>To play, choose a folder containing your own original Broderbund
            Stunts 1.1 game files in the launcher.</p>
  Url:
    homepage: https://commonloon102.github.io/restunts-bb11/
    bugtracker: https://github.com/CommonLoon102/restunts-bb11/issues
  Launchable:
    desktop-id:
    - restunts.desktop
  Screenshots:
  - default: true
    caption:
      C: Racing on the default track
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/CommonLoon102/restunts-bb11/main/screenshot.png
      lang: C
  ContentRating:
    oars-1.1: {}
---
