---
layout: app

permalink: /psx-vagrant-story/
description: "PC-native port of Vagrant Story"
license: "MIT"

icons:
  - psx-vagrant-story/icons/scalable/dev.someoneisworking.vagrantstory.svg

screenshots:
  - psx-vagrant-story/screenshot.png

authors:
  - name: "SomeoneIsWorking"
    url: "https://github.com/SomeoneIsWorking"

links:
  - type: GitHub
    url: SomeoneIsWorking/psx-vagrant-story
  - type: Download
    url: https://github.com/SomeoneIsWorking/psx-vagrant-story/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Vagrant Story Revamped
    X-OpenSU-BoxArt: psx/Vagrant Story (USA)
    GenericName: Role-playing game
    Comment: PC-native port of Vagrant Story
    Icon: dev.someoneisworking.vagrantstory
    Terminal: false
    Categories: Game
    Keywords: Vagrant Story
    StartupNotify: true
    Exec: vagrant_port
    X-AppImage-Version: v0.3.1
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|SomeoneIsWorking|psx-vagrant-story|latest|Vagrant_Story_Revamped-*-x86_64.AppImage.zsync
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
---
