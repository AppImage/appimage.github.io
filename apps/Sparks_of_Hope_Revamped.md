---
layout: app

permalink: /Sparks_of_Hope_Revamped/
description: "Plays Mario + Rabbids Sparks of Hope from your own files"
license: "MIT"

icons:
  - Sparks_of_Hope_Revamped/icons/scalable/io.github.SomeoneIsWorking.sparks-of-hope-revamped.svg

screenshots:
  - Sparks_of_Hope_Revamped/screenshot.png

authors:
  - name: "SomeoneIsWorking"
    url: "https://github.com/SomeoneIsWorking"

links:
  - type: GitHub
    url: SomeoneIsWorking/sparks-of-hope-revamped
  - type: Download
    url: https://github.com/SomeoneIsWorking/sparks-of-hope-revamped/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: 'Sparks of Hope: Revamped'
    Comment: Plays Mario + Rabbids Sparks of Hope from your own files
    Exec: sparks-of-hope
    Icon: io.github.SomeoneIsWorking.sparks-of-hope-revamped
    Categories: Game
    Terminal: false
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|SomeoneIsWorking|sparks-of-hope-revamped|latest|Sparks_of_Hope_Revamped-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: MIT

appdata:
  Type: desktop-application
  ID: io.github.SomeoneIsWorking.sparks-of-hope-revamped
  Name:
    C: 'Sparks of Hope: Revamped'
  Summary:
    C: Plays Mario + Rabbids Sparks of Hope from your own files
  Description:
    C: >-
      <p>A PC port of the Nintendo Switch game. It runs the original program from the player&apos;s own copy, update and keys,
      with 60 frames a second, resolutions up to 4K and Xbox button pictures.</p>
  
      <p>No game file or key is included. Not affiliated with Nintendo or Ubisoft.</p>
  ProjectLicense: MIT
  Url:
    homepage: https://github.com/SomeoneIsWorking/sparks-of-hope-revamped
  Launchable:
    desktop-id:
    - io.github.SomeoneIsWorking.sparks-of-hope-revamped.desktop
  ContentRating:
    oars-1.1: {}
---
