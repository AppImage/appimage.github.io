---
layout: app

permalink: /LF2-Port/
description: "Native port of Little Fighter 2 v2.0a"
license: "MIT"

icons:
  - LF2-Port/icons/scalable/io.github.SomeoneIsWorking.lf2-port.svg

screenshots:
  - LF2-Port/screenshot.png

authors:
  - name: "SomeoneIsWorking"
    url: "https://github.com/SomeoneIsWorking"

links:
  - type: GitHub
    url: SomeoneIsWorking/lf2-port
  - type: Download
    url: https://github.com/SomeoneIsWorking/lf2-port/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: LF2 Port
    GenericName: Fighting Game
    Comment: Native port of Little Fighter 2 v2.0a
    Exec: lf2
    Icon: io.github.SomeoneIsWorking.lf2-port
    Terminal: false
    Categories: Game
    Actions: SelectGame
    X-AppImage-Version: 0.2.1
  Desktop Action SelectGame:
    Name: Select Little Fighter 2 Game Files…
    Exec: lf2 --select-game
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|SomeoneIsWorking|lf2-port|latest|LF2-Port*x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: MIT

appdata:
  Type: desktop-application
  ID: io.github.SomeoneIsWorking.lf2-port
  Name:
    C: LF2 Port
  Summary:
    C: Native port of Little Fighter 2 v2.0a
  Description:
    C: >-
      <p>LF2 Port runs the original 32-bit game logic through a runtime JIT and provides native SDL3
            video, audio, input, and user interface implementations. Players supply their own complete
            Little Fighter 2 v2.0a game tree on first launch.</p>
  ProjectLicense: MIT
  Url:
    homepage: https://github.com/SomeoneIsWorking/lf2-port
  Launchable:
    desktop-id:
    - io.github.SomeoneIsWorking.lf2-port.desktop
  ContentRating:
    oars-1.1: {}
---
